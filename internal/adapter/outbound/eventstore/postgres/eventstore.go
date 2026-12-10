// Package postgres is the Postgres-backed implementation of the event store ports
// and repository adapters. It provides EventStore, Transactor, Notifier,
// NoopSnapshotStore, WallClock, and all four aggregate repositories.
package postgres

import (
	"context"
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// Compile-time assertions: verify all Postgres implementations satisfy their ports.
var (
	_ outbound.EventStore         = (*EventStore)(nil)
	_ outbound.EventTransferStore = (*EventStore)(nil)
	_ outbound.Transactor         = (*Transactor)(nil)
	_ outbound.EventNotifier      = (*Notifier)(nil)
	_ outbound.SnapshotStore      = NoopSnapshotStore{}
	_ outbound.Clock              = WallClock{}
	_ outbound.IDs                = UUIDGen{}
)

// ──────────────────────────────────────────────────────────────────────────────
// EventStore
// ──────────────────────────────────────────────────────────────────────────────

// EventStore is the Postgres-backed event store.
// It uses (xid8, seq) ordering to avoid the commit-visibility race that SERIAL
// has: xid8 values are monotonic and non-reusable, and pg_snapshot_xmin gives a
// safe watermark below which all transactions have committed.
//
// The stored xid is the "effective" xid: the transaction's xid plus the offset in
// eventsourcing.xid_epoch (see EnsureXIDEpoch), so that the order survives a restore
// into a cluster with a lower counter. The column default (eventsourcing.effective_xid)
// and the watermark (eventsourcing.xid_watermark) apply the offset; the Go code never
// sees it.
type EventStore struct {
	pool *pgxpool.Pool
}

func NewEventStore(pool *pgxpool.Pool) *EventStore {
	return &EventStore{pool: pool}
}

func (s *EventStore) Load(ctx context.Context, streamType string, id uuid.UUID) ([]eventsourcing.Event, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT stream_type, stream_id, version, event_type, data, metadata, occurred_at, recorded_at
		  FROM eventsourcing.events
		 WHERE stream_type = $1 AND stream_id = $2
		 ORDER BY version`,
		streamType, id)
	if err != nil {
		return nil, fmt.Errorf("eventstore.Load: %w", err)
	}
	defer rows.Close()

	var events []eventsourcing.Event

	for rows.Next() {
		var (
			e                eventsourcing.Event
			rawData, rawMeta []byte
		)
		if err := rows.Scan(
			&e.StreamType, &e.StreamID, &e.Version, &e.EventType,
			&rawData, &rawMeta,
			&e.OccurredAt, &e.RecordedAt,
		); err != nil {
			return nil, fmt.Errorf("eventstore.Load scan: %w", err)
		}

		e.Data = jsontext.Value(rawData)
		if len(rawMeta) > 0 {
			_ = json.Unmarshal(rawMeta, &e.Metadata)
		}

		events = append(events, e)
	}

	return events, rows.Err()
}

func (s *EventStore) LoadMany(
	ctx context.Context,
	streamType string,
	ids []uuid.UUID,
) (map[uuid.UUID][]eventsourcing.Event, error) {
	out := make(map[uuid.UUID][]eventsourcing.Event, len(ids))
	if len(ids) == 0 {
		return out, nil
	}

	rows, err := s.pool.Query(ctx, `
		SELECT stream_type, stream_id, version, event_type, data, metadata, occurred_at, recorded_at
		  FROM eventsourcing.events
		 WHERE stream_type = $1 AND stream_id = ANY($2)
		 ORDER BY stream_id, version`,
		streamType, ids)
	if err != nil {
		return nil, fmt.Errorf("eventstore.LoadMany: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			e                eventsourcing.Event
			rawData, rawMeta []byte
		)
		if err := rows.Scan(
			&e.StreamType, &e.StreamID, &e.Version, &e.EventType,
			&rawData, &rawMeta,
			&e.OccurredAt, &e.RecordedAt,
		); err != nil {
			return nil, fmt.Errorf("eventstore.LoadMany scan: %w", err)
		}

		e.Data = jsontext.Value(rawData)
		if len(rawMeta) > 0 {
			_ = json.Unmarshal(rawMeta, &e.Metadata)
		}

		out[e.StreamID] = append(out[e.StreamID], e)
	}

	return out, rows.Err()
}

func (s *EventStore) Append(ctx context.Context, a eventsourcing.Aggregate) (outbound.Cursor, error) {
	pending := a.Root().PendingEvents()
	if len(pending) == 0 {
		return nil, nil
	}

	tx, err := TxFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	var lastCursor outbound.Cursor

	for _, e := range pending {
		data, err := json.Marshal(e.Data)
		if err != nil {
			return nil, fmt.Errorf("eventstore.Append marshal data: %w", err)
		}

		meta, err := json.Marshal(e.Metadata)
		if err != nil {
			return nil, fmt.Errorf("eventstore.Append marshal meta: %w", err)
		}

		var (
			xid pgtype.Uint64
			seq int64
		)

		err = tx.QueryRow(ctx, `
			INSERT INTO eventsourcing.events
			  (stream_type, stream_id, version, event_type, data, metadata, occurred_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING xid, seq`,
			e.StreamType, e.StreamID, e.Version, e.EventType, data, meta, e.OccurredAt.UTC(),
		).Scan(&xid, &seq)
		if err != nil {
			if isUniqueViolation(err) {
				return nil, fmt.Errorf("%w: %w: stream %s/%s version %d",
					shared.ErrConflict, errOptimisticConflict, e.StreamType, e.StreamID, e.Version)
			}

			return nil, fmt.Errorf("eventstore.Append insert: %w", err)
		}

		lastCursor = encodeCursor(xid.Uint64, seq)

		if e.Version == 1 {
			if owned, ok := a.(eventsourcing.Owned); ok {
				_, err = tx.Exec(ctx, `
					INSERT INTO eventsourcing.aggregate_index (stream_type, stream_id, incident_id)
					VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
					e.StreamType, e.StreamID, owned.OwnerIncidentID())
				if err != nil {
					return nil, fmt.Errorf("eventstore.Append index: %w", err)
				}
			}
		}
	}

	a.Root().CommitPending()

	return lastCursor, nil
}

func (s *EventStore) Read(
	ctx context.Context,
	after outbound.Cursor,
	limit int,
) ([]eventsourcing.Event, outbound.Cursor, error) {
	afterXID, afterSeq := decodeCursor(after)

	rows, err := s.pool.Query(ctx, `
		SELECT stream_type, stream_id, version, event_type, data, metadata, occurred_at, recorded_at,
		       xid, seq
		  FROM eventsourcing.events
		 WHERE (xid, seq) > ($1, $2)
		   AND xid < eventsourcing.xid_watermark()
		 ORDER BY xid, seq
		 LIMIT $3`,
		pgtype.Uint64{Uint64: afterXID, Valid: true}, afterSeq, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("eventstore.Read: %w", err)
	}

	return scanCursorRows(rows, after)
}

// ReadIncident implements outbound.EventTransferStore. It reads with the same cursor and
// commit watermark as Read, restricted to the streams the aggregate index maps to the incident.
func (s *EventStore) ReadIncident(
	ctx context.Context,
	incidentID uuid.UUID,
	after outbound.Cursor,
	limit int,
) ([]eventsourcing.Event, outbound.Cursor, error) {
	afterXID, afterSeq := decodeCursor(after)

	rows, err := s.pool.Query(ctx, `
		SELECT e.stream_type, e.stream_id, e.version, e.event_type, e.data, e.metadata,
		       e.occurred_at, e.recorded_at, e.xid, e.seq
		  FROM eventsourcing.events e
		  JOIN eventsourcing.aggregate_index i
		    ON i.stream_type = e.stream_type AND i.stream_id = e.stream_id
		 WHERE i.incident_id = $1
		   AND (e.xid, e.seq) > ($2, $3)
		   AND e.xid < eventsourcing.xid_watermark()
		 ORDER BY e.xid, e.seq
		 LIMIT $4`,
		incidentID, pgtype.Uint64{Uint64: afterXID, Valid: true}, afterSeq, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("eventstore.ReadIncident: %w", err)
	}

	return scanCursorRows(rows, after)
}

// AppendReplicated implements outbound.EventTransferStore.
func (s *EventStore) AppendReplicated(
	ctx context.Context,
	incidentID uuid.UUID,
	events []eventsourcing.Event,
) (outbound.Cursor, error) {
	if len(events) == 0 {
		return nil, nil
	}

	tx, err := TxFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	var (
		lastCursor outbound.Cursor
		indexed    = make(map[[2]string]bool)
	)

	for _, e := range events {
		data, err := json.Marshal(e.Data)
		if err != nil {
			return nil, fmt.Errorf("eventstore.AppendReplicated marshal data: %w", err)
		}

		metadata := e.Metadata
		if metadata == nil {
			metadata = map[string]any{}
		}

		meta, err := json.Marshal(metadata)
		if err != nil {
			return nil, fmt.Errorf("eventstore.AppendReplicated marshal meta: %w", err)
		}

		// A zero RecordedAt falls back to the column default (now()).
		var recordedAt *time.Time

		if !e.RecordedAt.IsZero() {
			t := e.RecordedAt.UTC()
			recordedAt = &t
		}

		var (
			xid pgtype.Uint64
			seq int64
		)

		err = tx.QueryRow(ctx, `
			INSERT INTO eventsourcing.events
			  (stream_type, stream_id, version, event_type, data, metadata, occurred_at, recorded_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE($8, now()))
			RETURNING xid, seq`,
			e.StreamType, e.StreamID, e.Version, e.EventType, data, meta, e.OccurredAt.UTC(), recordedAt,
		).Scan(&xid, &seq)
		if err != nil {
			if isUniqueViolation(err) {
				return nil, fmt.Errorf("%w: %w: stream %s/%s version %d",
					shared.ErrConflict, errOptimisticConflict, e.StreamType, e.StreamID, e.Version)
			}

			return nil, fmt.Errorf("eventstore.AppendReplicated insert: %w", err)
		}

		lastCursor = encodeCursor(xid.Uint64, seq)

		stream := [2]string{e.StreamType, e.StreamID.String()}
		if indexed[stream] {
			continue
		}

		indexed[stream] = true

		if _, err := tx.Exec(ctx, `
			INSERT INTO eventsourcing.aggregate_index (stream_type, stream_id, incident_id)
			VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			e.StreamType, e.StreamID, incidentID); err != nil {
			return nil, fmt.Errorf("eventstore.AppendReplicated index: %w", err)
		}
	}

	return lastCursor, nil
}

// scanCursorRows collects the rows of Read and ReadIncident, which select the same columns
// followed by xid and seq. With no rows it returns the cursor it was given.
func scanCursorRows(rows pgx.Rows, after outbound.Cursor) ([]eventsourcing.Event, outbound.Cursor, error) {
	defer rows.Close()

	var (
		events []eventsourcing.Event
		cursor outbound.Cursor
	)

	for rows.Next() {
		var (
			e                eventsourcing.Event
			rawData, rawMeta []byte
			xid              pgtype.Uint64
			seq              int64
		)
		if err := rows.Scan(
			&e.StreamType, &e.StreamID, &e.Version, &e.EventType,
			&rawData, &rawMeta,
			&e.OccurredAt, &e.RecordedAt,
			&xid, &seq,
		); err != nil {
			return nil, nil, fmt.Errorf("eventstore.Read scan: %w", err)
		}

		e.Data = jsontext.Value(rawData)
		if len(rawMeta) > 0 {
			_ = json.Unmarshal(rawMeta, &e.Metadata)
		}

		events = append(events, e)
		cursor = encodeCursor(xid.Uint64, seq)
	}

	if rows.Err() != nil {
		return nil, nil, rows.Err()
	}

	if cursor == nil {
		cursor = after
	}

	return events, cursor, nil
}

// IsConflict reports whether err is an optimistic concurrency conflict.
func IsConflict(err error) bool { return errors.Is(err, errOptimisticConflict) }

// ──────────────────────────────────────────────────────────────────────────────
// Transactor
// ──────────────────────────────────────────────────────────────────────────────

type txKey struct{}

// Transactor implements outbound.Transactor using pgxpool.
type Transactor struct {
	pool *pgxpool.Pool
}

func NewTransactor(pool *pgxpool.Pool) *Transactor {
	return &Transactor{pool: pool}
}

func (t *Transactor) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	tx, err := t.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("transactor: begin: %w", err)
	}

	txCtx := context.WithValue(ctx, txKey{}, tx)
	if err := fn(txCtx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}

// TxFromCtx extracts the active pgx.Tx from the context, or returns an error if absent.
// Used by EventStore.Append and repositories to run queries within the write transaction.
func TxFromCtx(ctx context.Context) (pgx.Tx, error) {
	tx, ok := ctx.Value(txKey{}).(pgx.Tx)
	if !ok || tx == nil {
		return nil, fmt.Errorf("postgres eventstore: no transaction in context; call WithinTx first")
	}

	return tx, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Notifier (EventNotifier)
// ──────────────────────────────────────────────────────────────────────────────

type Notifier struct {
	pool    *pgxpool.Pool
	channel string
	mu      sync.Mutex
	conn    *pgxpool.Conn
}

func NewNotifier(pool *pgxpool.Pool, channel string) *Notifier {
	if channel == "" {
		channel = "events"
	}

	return &Notifier{pool: pool, channel: channel}
}

func (n *Notifier) Notify(ctx context.Context) error {
	_, err := n.pool.Exec(ctx, "NOTIFY "+pgx.Identifier{n.channel}.Sanitize())
	return err
}

func (n *Notifier) EnsureListening(ctx context.Context) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	return n.ensureListeningLocked(ctx)
}

func (n *Notifier) Wait(ctx context.Context) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if err := n.ensureListeningLocked(ctx); err != nil {
		return err
	}

	_, err := n.conn.Conn().WaitForNotification(ctx)
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		n.conn.Release()
		n.conn = nil
	}

	return err
}

func (n *Notifier) Close() {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.conn != nil {
		n.conn.Release()
		n.conn = nil
	}
}

func (n *Notifier) ensureListeningLocked(ctx context.Context) error {
	if n.conn != nil {
		return nil
	}

	conn, err := n.pool.Acquire(ctx)
	if err != nil {
		return err
	}

	if _, err := conn.Exec(ctx, "LISTEN "+pgx.Identifier{n.channel}.Sanitize()); err != nil {
		conn.Release()
		return err
	}

	n.conn = conn

	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// NoopSnapshotStore + WallClock
// ──────────────────────────────────────────────────────────────────────────────

type NoopSnapshotStore struct{}

func (NoopSnapshotStore) Load(_ context.Context, _ string, _ uuid.UUID, _ eventsourcing.Aggregate) (bool, error) {
	return false, nil
}
func (NoopSnapshotStore) Save(_ context.Context, _ eventsourcing.Aggregate) error { return nil }

type WallClock struct{}

func (WallClock) Now() time.Time { return time.Now().UTC() }

// UUIDGen implements outbound.IDs using the time-ordered UUID v7 generator.
// v7 ids sort chronologically, which reduces B-tree page splits on time-ordered
// insertions — a meaningful benefit on SD-card-backed storage.
type UUIDGen struct{}

func (UUIDGen) New() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		// NewV7 can fail only on an entropy exhaustion error that is itself
		// extremely rare. Fall back to v4 rather than propagating the error
		// through the outbound.IDs interface, which has no error return.
		return uuid.New()
	}

	return id
}

// ──────────────────────────────────────────────────────────────────────────────
// Helpers
// ──────────────────────────────────────────────────────────────────────────────

var errOptimisticConflict = errors.New("optimistic concurrency conflict")

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}

	return false
}

func encodeCursor(xid uint64, seq int64) outbound.Cursor {
	b := make([]byte, 16)
	binary.BigEndian.PutUint64(b, xid)
	binary.BigEndian.PutUint64(b[8:], uint64(seq)) // #nosec G115 -- sequence counter is nonnegative

	return b
}

func decodeCursor(c outbound.Cursor) (xid uint64, seq int64) {
	if len(c) < 16 {
		return 0, 0
	}

	xid = uint64(c[0])<<56 | uint64(c[1])<<48 | uint64(c[2])<<40 | uint64(c[3])<<32 |
		uint64(c[4])<<24 | uint64(c[5])<<16 | uint64(c[6])<<8 | uint64(c[7])
	seq = int64(c[8])<<56 | int64(c[9])<<48 | int64(c[10])<<40 | int64(c[11])<<32 |
		int64(c[12])<<24 | int64(c[13])<<16 | int64(c[14])<<8 | int64(c[15])

	return
}

// CursorReached implements outbound.CursorOrder: cursors order by (xid, seq).
func (s *EventStore) CursorReached(have, want outbound.Cursor) bool {
	if len(have) < 16 {
		return false
	}

	hx, hs := decodeCursor(have)
	wx, ws := decodeCursor(want)

	return hx > wx || (hx == wx && hs >= ws)
}

var _ outbound.CursorOrder = (*EventStore)(nil)
