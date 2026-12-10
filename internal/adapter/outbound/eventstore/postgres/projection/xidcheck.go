package projection

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
// pg_snapshot_xmax (plus the offset, see EnsureXIDEpoch) is the next xid the cluster will assign, so an xid
// at or above it cannot come from this cluster's lifetime. That is true for committed events whatever the transactions in flight do,
// so the check needs no time window.
type XIDReport struct {
	// Xmin is the oldest transaction in flight and Xmax the next xid to be assigned, both plus Offset: the
	// effective xids the events store (see eventsourcing.xid_epoch).
	Xmin, Xmax uint64
	// Offset is the xid offset in use, see postgres.EnsureXIDEpoch.
	Offset int64
	// MaxXID is the highest xid of any stored event, 0 when there are none. It belongs below Xmax.
	MaxXID uint64
	// Unreadable counts the events with an xid at or above Xmax; MinSeq and MaxSeq bound them.
	Unreadable     int64
	MinSeq, MaxSeq int64
	// AheadCursors names the projections whose cursor is at or above Xmax.
	AheadCursors []string
	// MisorderedStreams counts the streams in which an event has a higher xid than the event with the next
	// version: replayed in (xid, seq) order, the later change is applied before the earlier one. Example names
	// one of them. Only a full check looks for these.
	MisorderedStreams int64
	Example           string
}

// OK reports whether the event order is intact.
func (r XIDReport) OK() bool {
	return r.Unreadable == 0 && len(r.AheadCursors) == 0 && r.MisorderedStreams == 0
}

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

	if r.MisorderedStreams > 0 {
		parts = append(parts, fmt.Sprintf(
			"%d streams (for example %s) hold an event with a higher transaction id than the next version, "+
				"so a replay applies their changes out of order",
			r.MisorderedStreams, r.Example))
	}

	return strings.Join(parts, "; ")
}

// Attrs returns the report as typed log attributes.
func (r XIDReport) Attrs() []slog.Attr {
	return []slog.Attr{
		slog.Uint64("xmin", r.Xmin),
		slog.Uint64("xmax", r.Xmax),
		slog.Int64("xid_offset", r.Offset),
		slog.Uint64("max_event_xid", r.MaxXID),
		slog.Int64("unreadable_events", r.Unreadable),
		slog.Int64("unreadable_min_seq", r.MinSeq),
		slog.Int64("unreadable_max_seq", r.MaxSeq),
		slog.String("ahead_cursors", strings.Join(r.AheadCursors, ",")),
		slog.Int64("misordered_streams", r.MisorderedStreams),
		slog.String("misordered_example", r.Example),
	}
}

// CheckXIDs looks for events and projector cursors the projector can never reach, and for streams whose events
// are out of order, see XIDReport.
func CheckXIDs(ctx context.Context, pool *pgxpool.Pool) (XIDReport, error) {
	return checkOrder(ctx, pool, true)
}

// checkOrder is CheckXIDs, with the pass over every stream optional. Without it the queries are range scans on
// events_xid_seq_idx and return at once on a healthy database; with it every event is visited once (a join on
// the primary key), which is right when a rebuild is decided and when a leadership starts, not once a minute.
func checkOrder(ctx context.Context, pool *pgxpool.Pool, streams bool) (XIDReport, error) {
	var (
		report             XIDReport
		xmin, xmax, maxXID pgtype.Uint64
		minSeq, maxSeq     pgtype.Int8
	)

	// One statement, so the counts and the counter come from the same snapshot.
	err := pool.QueryRow(ctx, `
		SELECT eventsourcing.xid_watermark(),
		       eventsourcing.xid_horizon(),
		       eventsourcing.current_xid_offset(),
		       (SELECT count(*) FROM eventsourcing.events WHERE xid >= eventsourcing.xid_horizon()),
		       (SELECT min(seq) FROM eventsourcing.events WHERE xid >= eventsourcing.xid_horizon()),
		       (SELECT max(seq) FROM eventsourcing.events WHERE xid >= eventsourcing.xid_horizon()),
		       (SELECT max(xid) FROM eventsourcing.events)`,
	).Scan(&xmin, &xmax, &report.Offset, &report.Unreadable, &minSeq, &maxSeq, &maxXID)
	if err != nil {
		return XIDReport{}, fmt.Errorf("check event transaction ids: %w", err)
	}

	report.Xmin, report.Xmax = xmin.Uint64, xmax.Uint64
	report.MaxXID = maxXID.Uint64
	report.MinSeq, report.MaxSeq = minSeq.Int64, maxSeq.Int64

	if streams {
		var example pgtype.Text

		err := pool.QueryRow(ctx, `
			SELECT count(DISTINCT (a.stream_type, a.stream_id)),
			       (array_agg(a.stream_type || '/' || a.stream_id::text ORDER BY a.seq))[1]
			  FROM eventsourcing.events a
			  JOIN eventsourcing.events b
			    ON b.stream_type = a.stream_type AND b.stream_id = a.stream_id AND b.version = a.version + 1
			 WHERE a.xid > b.xid`,
		).Scan(&report.MisorderedStreams, &example)
		if err != nil {
			return XIDReport{}, fmt.Errorf("check event order within streams: %w", err)
		}

		report.Example = example.String
	}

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
