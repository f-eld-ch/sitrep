// Package inmem provides in-memory implementations of the write-side ports.
//
// These are real adapters, not test scaffolding: they prove a second
// implementation is possible and let every core/service test run without
// a database. Scope is write-side only — no read-model implementations.
package inmem

import (
	"context"
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// Compile-time assertions: verify inmem implementations satisfy their ports.
var (
	_ outbound.EventStore         = (*EventStore)(nil)
	_ outbound.EventTransferStore = (*EventStore)(nil)
	_ outbound.Transactor         = (*Transactor)(nil)
	_ outbound.EventNotifier      = (*Notifier)(nil)
	_ outbound.SnapshotStore      = SnapshotStore{}
	_ outbound.Clock              = WallClock{}
	_ outbound.IDs                = UUIDGen{}
	_ outbound.MessageCounter     = (*MessageCounter)(nil)
	_ outbound.Projector          = (*Projector)(nil)
)

// ──────────────────────────────────────────────────────────────────────────────
// EventStore
// ──────────────────────────────────────────────────────────────────────────────

type streamKey struct {
	streamType string
	id         uuid.UUID
}

// EventStore is an in-memory event store safe for concurrent use.
type EventStore struct {
	mu      sync.RWMutex
	streams map[streamKey][]eventsourcing.Event
	global  []eventsourcing.Event
	seq     atomic.Int64
	// owners is the in-memory aggregate index: the incident each stream belongs to.
	owners map[streamKey]uuid.UUID
}

func NewEventStore() *EventStore {
	return &EventStore{
		streams: make(map[streamKey][]eventsourcing.Event),
		owners:  make(map[streamKey]uuid.UUID),
	}
}

func (s *EventStore) Load(_ context.Context, streamType string, id uuid.UUID) ([]eventsourcing.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := streamKey{streamType: streamType, id: id}

	events := s.streams[key]
	if len(events) == 0 {
		return nil, nil
	}

	out := make([]eventsourcing.Event, len(events))
	copy(out, events)

	return out, nil
}

func (s *EventStore) LoadMany(
	ctx context.Context,
	streamType string,
	ids []uuid.UUID,
) (map[uuid.UUID][]eventsourcing.Event, error) {
	out := make(map[uuid.UUID][]eventsourcing.Event, len(ids))

	for _, id := range ids {
		events, err := s.Load(ctx, streamType, id)
		if err != nil {
			return nil, err
		}

		if len(events) > 0 {
			out[id] = events
		}
	}

	return out, nil
}

func (s *EventStore) Append(_ context.Context, a eventsourcing.Aggregate) (outbound.Cursor, error) {
	pending := a.Root().PendingEvents()
	if len(pending) == 0 {
		return nil, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := streamKey{streamType: a.AggregateType(), id: a.Root().ID()}
	existing := s.streams[key]

	if len(existing) > 0 && pending[0].Version != len(existing)+1 {
		return nil, fmt.Errorf("%w: inmem: optimistic conflict on %s/%s: expected v%d, got v%d",
			shared.ErrConflict, a.AggregateType(), a.Root().ID(), len(existing)+1, pending[0].Version)
	}

	var lastSeq int64

	for _, e := range pending {
		// Round-trip through JSON so Apply decoding is exercised in service tests.
		data, err := json.Marshal(e.Data)
		if err != nil {
			return nil, fmt.Errorf("inmem: marshal event data: %w", err)
		}

		e.Data = jsontext.Value(data)
		e.RecordedAt = time.Now().UTC()

		lastSeq = s.seq.Add(1)

		existing = append(existing, e)
		s.global = append(s.global, e)
	}

	s.streams[key] = existing

	if pending[0].Version == 1 {
		if owned, ok := a.(eventsourcing.Owned); ok {
			s.owners[key] = owned.OwnerIncidentID()
		}
	}

	a.Root().CommitPending()

	return encodeInmemCursor(lastSeq), nil
}

func (s *EventStore) Read(
	_ context.Context,
	after outbound.Cursor,
	limit int,
) ([]eventsourcing.Event, outbound.Cursor, error) {
	afterSeq := decodeInmemCursor(after)

	s.mu.RLock()
	defer s.mu.RUnlock()

	var (
		out     []eventsourcing.Event
		lastSeq int64
	)

	for i, e := range s.global {
		eSeq := int64(i + 1)
		if eSeq > afterSeq {
			out = append(out, e)
			lastSeq = eSeq

			if len(out) >= limit {
				break
			}
		}
	}

	cursor := after
	if len(out) > 0 {
		cursor = encodeInmemCursor(lastSeq)
	}

	return out, cursor, nil
}

// ReadIncident implements outbound.EventTransferStore.
func (s *EventStore) ReadIncident(
	_ context.Context,
	incidentID uuid.UUID,
	after outbound.Cursor,
	limit int,
) ([]eventsourcing.Event, outbound.Cursor, error) {
	afterSeq := decodeInmemCursor(after)

	s.mu.RLock()
	defer s.mu.RUnlock()

	var (
		out     []eventsourcing.Event
		lastSeq int64
	)

	for i, e := range s.global {
		eSeq := int64(i + 1)
		if eSeq <= afterSeq {
			continue
		}

		if owner, ok := s.owners[streamKey{streamType: e.StreamType, id: e.StreamID}]; !ok || owner != incidentID {
			continue
		}

		out = append(out, e)
		lastSeq = eSeq

		if len(out) >= limit {
			break
		}
	}

	cursor := after
	if len(out) > 0 {
		cursor = encodeInmemCursor(lastSeq)
	}

	return out, cursor, nil
}

// AppendReplicated implements outbound.EventTransferStore. Unlike the SQL stores it also
// refuses a gap in a stream's versions.
func (s *EventStore) AppendReplicated(
	_ context.Context,
	incidentID uuid.UUID,
	events []eventsourcing.Event,
) (outbound.Cursor, error) {
	if len(events) == 0 {
		return nil, nil
	}

	// Encode first so that a bad payload leaves the store untouched.
	prepared := make([]eventsourcing.Event, 0, len(events))

	for _, e := range events {
		data, err := json.Marshal(e.Data)
		if err != nil {
			return nil, fmt.Errorf("inmem: marshal event data: %w", err)
		}

		e.Data = jsontext.Value(data)

		if e.Metadata == nil {
			e.Metadata = map[string]any{}
		}

		if e.RecordedAt.IsZero() {
			e.RecordedAt = time.Now()
		}

		e.RecordedAt = e.RecordedAt.UTC()
		e.OccurredAt = e.OccurredAt.UTC()
		prepared = append(prepared, e)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Check every event against the stream as it will look after the earlier events of the
	// batch, before writing any, so a conflict leaves the store untouched.
	next := make(map[streamKey]int)

	for _, e := range prepared {
		key := streamKey{streamType: e.StreamType, id: e.StreamID}

		expected, ok := next[key]
		if !ok {
			expected = len(s.streams[key]) + 1
		}

		if e.Version != expected {
			return nil, fmt.Errorf("%w: inmem: stream %s/%s expects v%d, got v%d",
				shared.ErrConflict, e.StreamType, e.StreamID, expected, e.Version)
		}

		next[key] = expected + 1
	}

	var lastSeq int64

	for _, e := range prepared {
		key := streamKey{streamType: e.StreamType, id: e.StreamID}

		lastSeq = s.seq.Add(1)

		s.streams[key] = append(s.streams[key], e)
		s.global = append(s.global, e)

		if _, ok := s.owners[key]; !ok {
			s.owners[key] = incidentID
		}
	}

	return encodeInmemCursor(lastSeq), nil
}

func encodeInmemCursor(seq int64) outbound.Cursor {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(seq)) // #nosec G115 -- sequence counter is nonnegative

	return b
}

func decodeInmemCursor(c outbound.Cursor) int64 {
	if len(c) < 8 {
		return 0
	}

	return int64(c[0])<<56 | int64(c[1])<<48 | int64(c[2])<<40 | int64(c[3])<<32 |
		int64(c[4])<<24 | int64(c[5])<<16 | int64(c[6])<<8 | int64(c[7])
}

// ──────────────────────────────────────────────────────────────────────────────
// Transactor — no-op that still enforces "call WithinTx first"
// ──────────────────────────────────────────────────────────────────────────────

type txKey struct{}

type Transactor struct{}

func NewTransactor() *Transactor { return &Transactor{} }

func (t *Transactor) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	txCtx := context.WithValue(ctx, txKey{}, true)
	return fn(txCtx)
}

// ──────────────────────────────────────────────────────────────────────────────
// EventNotifier — in-process channel
// ──────────────────────────────────────────────────────────────────────────────

type Notifier struct {
	ch chan struct{}
}

func NewNotifier() *Notifier {
	return &Notifier{ch: make(chan struct{}, 16)}
}

func (n *Notifier) Notify(_ context.Context) error {
	select {
	case n.ch <- struct{}{}:
	default:
	}

	return nil
}

func (n *Notifier) Wait(ctx context.Context) error {
	select {
	case <-n.ch:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// SnapshotStore — no-op
// ──────────────────────────────────────────────────────────────────────────────

type SnapshotStore struct{}

func (SnapshotStore) Load(_ context.Context, _ string, _ uuid.UUID, _ eventsourcing.Aggregate) (bool, error) {
	return false, nil
}
func (SnapshotStore) Save(_ context.Context, _ eventsourcing.Aggregate) error { return nil }

// ──────────────────────────────────────────────────────────────────────────────
// IDs + Clock
// ──────────────────────────────────────────────────────────────────────────────

type UUIDGen struct{}

func (UUIDGen) New() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New()
	}

	return id
}

type WallClock struct{}

func (WallClock) Now() time.Time { return time.Now().UTC() }

// ──────────────────────────────────────────────────────────────────────────────
// MessageCounter — in-memory atomic counter per incident
// ──────────────────────────────────────────────────────────────────────────────

// MessageCounter is a thread-safe per-incident sequence counter for use in
// service tests. Unlike the Postgres variant it does not require a transaction.
type MessageCounter struct {
	mu       sync.Mutex
	counters map[string]int
}

func NewMessageCounter() *MessageCounter {
	return &MessageCounter{counters: make(map[string]int)}
}

func (c *MessageCounter) Next(_ context.Context, incidentID shared.IncidentID) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.counters[incidentID.String()]++

	return c.counters[incidentID.String()], nil
}

// Seed implements outbound.MessageCounter.
func (c *MessageCounter) Seed(_ context.Context, incidentID shared.IncidentID, last int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.counters[incidentID.String()] = max(c.counters[incidentID.String()], last)

	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Projector — no-op for testing; satisfies outbound.Projector
// ──────────────────────────────────────────────────────────────────────────────

// Projector is a no-op projector for service-level tests where read-model
// correctness is tested separately against a real Postgres instance. It blocks
// until ctx is cancelled, exactly like the real projector does.
type Projector struct{}

func NewProjector() *Projector { return &Projector{} }

func (p *Projector) Run(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

// CursorReached implements outbound.CursorOrder.
func (s *EventStore) CursorReached(have, want outbound.Cursor) bool {
	return len(have) >= 8 && decodeInmemCursor(have) >= decodeInmemCursor(want)
}

var _ outbound.CursorOrder = (*EventStore)(nil)
