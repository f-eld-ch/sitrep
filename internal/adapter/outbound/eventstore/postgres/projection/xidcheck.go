package projection

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrUnreadableEvents is returned when the event store holds events, or a projector holds a cursor,
// whose transaction id this cluster has never issued. See XIDReport.
var ErrUnreadableEvents = errors.New("the event store holds transaction ids this cluster has not issued")

// XIDReport is the result of CheckXIDs.
//
// The projector reads events ordered by (xid, seq) and only those whose xid is below the xmin of the
// current snapshot. The xid is the id of the Postgres transaction that wrote the event, and the counter
// that issues it belongs to the cluster, not to the data. A dump and restore into a cluster whose counter
// is lower keeps the stored xids and restarts the counter, so after it:
//
//   - events written before the restore look as if they were written by transactions that have not
//     committed yet; the projector never reads them, and a rebuild of a read model silently drops them;
//   - a projector cursor restored with the data points beyond every event written after the restore,
//     so those are never read either.
//
// pg_snapshot_xmax is the next xid the cluster will assign, so an xid at or above it cannot come from
// this cluster's lifetime. That is true for committed events whatever the transactions in flight do,
// so the check needs no time window.
type XIDReport struct {
	// Xmin is the oldest transaction in flight and Xmax the next xid to be assigned.
	Xmin, Xmax uint64
	// Unreadable counts the events with an xid at or above Xmax; MinSeq and MaxSeq bound them.
	Unreadable     int64
	MinSeq, MaxSeq int64
	// AheadCursors names the projections whose cursor is at or above Xmax.
	AheadCursors []string
}

// OK reports whether the event order is intact.
func (r XIDReport) OK() bool { return r.Unreadable == 0 && len(r.AheadCursors) == 0 }

// Summary describes the problem in one sentence for an operator; empty when OK.
func (r XIDReport) Summary() string {
	if r.OK() {
		return ""
	}

	var parts []string

	if r.Unreadable > 0 {
		parts = append(parts, fmt.Sprintf(
			"%d events (seq %d to %d) carry a transaction id at or above %d, which this cluster has not issued yet",
			r.Unreadable, r.MinSeq, r.MaxSeq, r.Xmax))
	}

	if len(r.AheadCursors) > 0 {
		parts = append(parts, fmt.Sprintf(
			"the cursors of %s are at or above %d, so events written since the restore are never read",
			strings.Join(r.AheadCursors, ", "), r.Xmax))
	}

	return strings.Join(parts, "; ")
}

// Attrs returns the report as typed log attributes.
func (r XIDReport) Attrs() []slog.Attr {
	return []slog.Attr{
		slog.Uint64("xmin", r.Xmin),
		slog.Uint64("xmax", r.Xmax),
		slog.Int64("unreadable_events", r.Unreadable),
		slog.Int64("unreadable_min_seq", r.MinSeq),
		slog.Int64("unreadable_max_seq", r.MaxSeq),
		slog.String("ahead_cursors", strings.Join(r.AheadCursors, ",")),
	}
}

// CheckXIDs looks for events and projector cursors the projector can never reach, see XIDReport. Both
// queries are range scans on events_xid_seq_idx and return at once on a healthy database.
func CheckXIDs(ctx context.Context, pool *pgxpool.Pool) (XIDReport, error) {
	var (
		report         XIDReport
		xmin, xmax     pgtype.Uint64
		minSeq, maxSeq pgtype.Int8
	)

	// One statement, so the counts and the counter come from the same snapshot.
	err := pool.QueryRow(ctx, `
		SELECT pg_snapshot_xmin(pg_current_snapshot()),
		       pg_snapshot_xmax(pg_current_snapshot()),
		       (SELECT count(*) FROM eventsourcing.events WHERE xid >= pg_snapshot_xmax(pg_current_snapshot())),
		       (SELECT min(seq) FROM eventsourcing.events WHERE xid >= pg_snapshot_xmax(pg_current_snapshot())),
		       (SELECT max(seq) FROM eventsourcing.events WHERE xid >= pg_snapshot_xmax(pg_current_snapshot()))`,
	).Scan(&xmin, &xmax, &report.Unreadable, &minSeq, &maxSeq)
	if err != nil {
		return XIDReport{}, fmt.Errorf("check event transaction ids: %w", err)
	}

	report.Xmin, report.Xmax = xmin.Uint64, xmax.Uint64
	report.MinSeq, report.MaxSeq = minSeq.Int64, maxSeq.Int64

	rows, err := pool.Query(ctx,
		`SELECT name, cursor FROM eventsourcing.projection_checkpoint WHERE cursor IS NOT NULL ORDER BY name`)
	if err != nil {
		return XIDReport{}, fmt.Errorf("check projection cursors: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			name   string
			cursor []byte
		)

		if err := rows.Scan(&name, &cursor); err != nil {
			return XIDReport{}, fmt.Errorf("check projection cursors: %w", err)
		}

		if xid, ok := cursorXID(cursor); ok && xid >= report.Xmax {
			report.AheadCursors = append(report.AheadCursors, name)
		}
	}

	if err := rows.Err(); err != nil {
		return XIDReport{}, fmt.Errorf("check projection cursors: %w", err)
	}

	return report, nil
}

// cursorXID returns the xid of a cursor: 8 bytes xid and 8 bytes seq, big endian (see the event store).
// A cursor of any other length is "from the start" and has none.
func cursorXID(cursor []byte) (uint64, bool) {
	if len(cursor) < 16 {
		return 0, false
	}

	return binary.BigEndian.Uint64(cursor[:8]), true
}
