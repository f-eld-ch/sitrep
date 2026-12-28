package postgres

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// xidEpochMargin is added when the offset is raised, on top of the room the oldest running transaction needs.
// It is a variable only so that a test can show the offset does not depend on it. bigint has room for it many times over.
var xidEpochMargin int64 = 1_000_000

// XIDEpoch is what EnsureXIDEpoch found and did.
type XIDEpoch struct {
	// Offset is the offset in use after the call, Previous the one before.
	Offset, Previous int64
	// Bumped is set when the offset was raised.
	Bumped bool
	// Blocked is set when the offset should have been raised but was not, because events were written
	// after the restore (see EnsureXIDEpoch). LateEvents counts them.
	Blocked    bool
	LateEvents int64
	// Highest is the highest xid of any event or projector cursor, Horizon the first effective xid the
	// cluster will issue, both before the call.
	Highest, Horizon int64
}

// EnsureXIDEpoch keeps the stored xids below the counter of this cluster, by raising the offset in
// eventsourcing.xid_epoch. Call it at startup, before anything writes events.
//
// After a dump and restore into a cluster whose counter is lower, the stored xids (and the projector
// cursors) are above what the cluster will issue for a long time. The offset is raised so that the next
// effective xid is above all of them: new events then sort after the old ones, and the old ones are below
// the watermark and readable. Nothing stored is changed.
//
// It does not raise the offset when events were written after the restore. Those have low xids and sort
// before the old events, and raising the offset would hide that from the check of the projector without
// repairing it: a cursor that sits at an old xid would never read them. They have to be renumbered by
// hand first. The result then has Blocked set and the problem stays visible.
//
// Replicas that start together are serialised by a row lock; the second finds nothing left to do. A healthy
// start never locks the events. When it finds something to do, it locks the events against writers first
// (which waits for transactions that are inserting), so an event that is still in flight is seen, and no
// writer reads the old offset between the check and the update.
func EnsureXIDEpoch(ctx context.Context, pool *pgxpool.Pool) (XIDEpoch, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return XIDEpoch{}, fmt.Errorf("xid epoch: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	var res XIDEpoch

	if err := tx.QueryRow(ctx, `SELECT xid_offset FROM eventsourcing.xid_epoch FOR UPDATE`).
		Scan(&res.Previous); err != nil {
		return XIDEpoch{}, fmt.Errorf("xid epoch: read the offset: %w", err)
	}

	res.Offset = res.Previous

	_, _, err = inspectXIDs(ctx, tx, &res)
	if err != nil {
		return XIDEpoch{}, err
	}

	if res.Highest < res.Horizon {
		return res, nil // every stored xid is one this cluster has issued
	}

	// SHARE ROW EXCLUSIVE conflicts with the ROW EXCLUSIVE of an insert and with itself, not with reads.
	// Look again under it: an insert that was in flight is now committed, and later ones wait for the update.
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '30s'`); err != nil {
		return XIDEpoch{}, fmt.Errorf("xid epoch: %w", err)
	}

	if _, err := tx.Exec(ctx, `LOCK TABLE eventsourcing.events IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return XIDEpoch{}, fmt.Errorf("xid epoch: lock the events: %w", err)
	}

	xmin, evidenceSeq, err := inspectXIDs(ctx, tx, &res)
	if err != nil {
		return XIDEpoch{}, err
	}

	if res.Highest < res.Horizon {
		return res, nil
	}

	// Events written after the evidence of the old cluster, with xids below the horizon: written after the restore.
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FROM eventsourcing.events WHERE seq > $1 AND xid < eventsourcing.xid_horizon()`,
		evidenceSeq,
	).Scan(&res.LateEvents); err != nil {
		return XIDEpoch{}, fmt.Errorf("xid epoch: look for events after the restore: %w", err)
	}

	if res.LateEvents > 0 {
		res.Blocked = true

		slog.ErrorContext(
			ctx,
			"events were written after the restore, so the xid offset is not raised: renumber them first",
			slog.Int64("events_after_restore", res.LateEvents),
			slog.Int64("highest_xid", res.Highest),
			slog.Int64("horizon", res.Horizon),
			slog.Int64("xid_offset", res.Offset),
		)

		return res, nil
	}

	// A transaction that is running now has a raw xid of at least xmin, and takes the new offset when it inserts:
	// with the offset based on xmin even the oldest of them gets an xid above Highest. Newer ones are above anyway.
	res.Offset = res.Highest - int64(xmin) + 1 + xidEpochMargin //nolint:gosec // see above

	if _, err := tx.Exec(ctx, `UPDATE eventsourcing.xid_epoch SET xid_offset = $1`, res.Offset); err != nil {
		return XIDEpoch{}, fmt.Errorf("xid epoch: raise the offset: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return XIDEpoch{}, fmt.Errorf("xid epoch: %w", err)
	}

	res.Bumped = true

	slog.WarnContext(
		ctx,
		"the transaction counter of this cluster is behind the stored event xids (a restore?): the xid offset was raised",
		slog.Int64("previous_offset", res.Previous),
		slog.Int64("xid_offset", res.Offset),
		slog.Int64("highest_xid", res.Highest),
		slog.Int64("horizon", res.Horizon),
	)

	return res, nil
}

// inspectXIDs reads what the events and the projector cursors say about the cluster and fills res.Highest and
// res.Horizon. It returns the xmin of the cluster (the oldest transaction still running) and the position in the event log where the evidence of
// another cluster ends: the last such event, or the position of a cursor that is ahead of the counter.
func inspectXIDs(ctx context.Context, tx pgx.Tx, res *XIDEpoch) (uint64, int64, error) {
	var (
		xmin, xmax, maxEventXID pgtype.Uint64
		unreadableMaxSeq        pgtype.Int8
	)

	// Horizon is the xmax of the cluster in effective terms; an event at or above it is from another cluster.
	err := tx.QueryRow(ctx, `
		SELECT pg_snapshot_xmax(pg_current_snapshot()), pg_snapshot_xmin(pg_current_snapshot()),
		       (SELECT max(xid) FROM eventsourcing.events),
		       (SELECT max(seq) FROM eventsourcing.events WHERE xid >= eventsourcing.xid_horizon())`,
	).Scan(&xmax, &xmin, &maxEventXID, &unreadableMaxSeq)
	if err != nil {
		return 0, 0, fmt.Errorf("xid epoch: look at the events: %w", err)
	}

	res.Horizon = int64(xmax.Uint64) + res.Offset //nolint:gosec // xids stay far below 2^63
	res.Highest = int64(maxEventXID.Uint64)       //nolint:gosec // see above

	// The cursors count too: one restored with the data can be ahead of every event that is left, for
	// example after retention moved the events it pointed at to the archive.
	rows, err := tx.Query(ctx, `SELECT cursor FROM eventsourcing.projection_checkpoint WHERE cursor IS NOT NULL`)
	if err != nil {
		return 0, 0, fmt.Errorf("xid epoch: read the cursors: %w", err)
	}

	evidenceSeq := unreadableMaxSeq.Int64

	for rows.Next() {
		var cursor []byte
		if err := rows.Scan(&cursor); err != nil {
			rows.Close()

			return 0, 0, fmt.Errorf("xid epoch: read the cursors: %w", err)
		}

		if len(cursor) < 16 {
			continue
		}

		xid := int64(binary.BigEndian.Uint64(cursor[:8])) //nolint:gosec // see above
		seq := int64(binary.BigEndian.Uint64(cursor[8:])) //nolint:gosec // see above

		if xid > res.Highest {
			res.Highest = xid
		}

		if xid >= res.Horizon && seq > evidenceSeq {
			evidenceSeq = seq
		}
	}

	rows.Close()

	if err := rows.Err(); err != nil {
		return 0, 0, fmt.Errorf("xid epoch: read the cursors: %w", err)
	}

	return xmin.Uint64, evidenceSeq, nil
}
