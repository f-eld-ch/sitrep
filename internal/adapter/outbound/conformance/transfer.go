package conformance

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// RunEventTransfer runs the sub-suite for reading an incident's events, appending events
// that were produced elsewhere, and seeding message counters.
func RunEventTransfer(t *testing.T, f Factory) {
	t.Helper()

	t.Run("ReadIncident_OnlyTheIncidentsStreamsInCommitOrder", func(t *testing.T) {
		b := f(t)
		if b.Transfer == nil {
			t.Skip("backend has no event transfer store")
		}

		incident, other := uuid.New(), uuid.New()
		a1, a2 := newOwnedWidget(uuid.New(), incident), newOwnedWidget(uuid.New(), incident)
		foreign := newOwnedWidget(uuid.New(), other)

		// Commit order: a1 v1, foreign v1, a2 v1, a1 v2 (each append is its own transaction).
		trackWidget(a1, widgetCreated{Name: "a1"})
		appendAll(t, b, a1)
		trackWidget(foreign, widgetCreated{Name: "foreign"})
		appendAll(t, b, foreign)
		trackWidget(a2, widgetCreated{Name: "a2"})
		appendAll(t, b, a2)

		a1 = loadOwned(t, b, a1.Root().ID(), incident)
		trackWidget(a1, widgetRenamed{Name: "a1 renamed"})
		appendAll(t, b, a1)

		events, cursor, err := b.Transfer.ReadIncident(t.Context(), incident, nil, 100)
		require.NoError(t, err)

		assert.Equal(t, []string{"a1", "a2", "a1 renamed"}, payloadNames(t, events))
		assert.Equal(t, []int{1, 1, 2}, versions(events))

		// Paging: a small limit walks the same events, and an exhausted cursor stays put.
		first, c1, err := b.Transfer.ReadIncident(t.Context(), incident, nil, 2)
		require.NoError(t, err)
		assert.Equal(t, []string{"a1", "a2"}, payloadNames(t, first))

		rest, c2, err := b.Transfer.ReadIncident(t.Context(), incident, c1, 2)
		require.NoError(t, err)
		assert.Equal(t, []string{"a1 renamed"}, payloadNames(t, rest))

		none, c3, err := b.Transfer.ReadIncident(t.Context(), incident, c2, 2)
		require.NoError(t, err)
		assert.Empty(t, none)
		assert.Equal(t, c2, c3, "an empty page returns the cursor it was given")
		assert.Equal(t, cursor, c2)

		// Another incident's events never show up, and an unknown incident has none.
		foreignEvents, _, err := b.Transfer.ReadIncident(t.Context(), other, nil, 100)
		require.NoError(t, err)
		assert.Equal(t, []string{"foreign"}, payloadNames(t, foreignEvents))

		unknown, _, err := b.Transfer.ReadIncident(t.Context(), uuid.New(), nil, 100)
		require.NoError(t, err)
		assert.Empty(t, unknown)
	})

	t.Run("AppendReplicated_KeepsTheEventsExactlyAsGiven", func(t *testing.T) {
		b := f(t)
		if b.Transfer == nil {
			t.Skip("backend has no event transfer store")
		}

		incident := uuid.New()
		s1, s2 := uuid.New(), uuid.New()
		occurred := time.Date(2026, 1, 2, 3, 4, 5, 123456000, time.UTC)
		recorded := time.Date(2026, 1, 2, 3, 4, 6, 654321000, time.UTC)

		events := []eventsourcing.Event{
			replicated(s1, 1, "widgetCreated", `{"Name":"one"}`, occurred, recorded),
			replicated(s2, 1, "widgetCreated", `{"Name":"two"}`, occurred.Add(time.Second), recorded.Add(time.Second)),
			replicated(
				s1,
				2,
				"widgetRenamed",
				`{ "Name" : "one renamed" }`,
				occurred.Add(2*time.Second),
				recorded.Add(2*time.Second),
			),
		}
		events[0].Metadata = map[string]any{
			"actor":                         "alice",
			eventsourcing.OriginMetadataKey: map[string]any{"kind": "import"},
		}

		appendReplicated(t, b, incident, events)

		got, _, err := b.Transfer.ReadIncident(t.Context(), incident, nil, 100)
		require.NoError(t, err)
		require.Len(t, got, 3)

		for i, want := range events {
			assert.Equal(t, want.StreamType, got[i].StreamType)
			assert.Equal(t, want.StreamID, got[i].StreamID)
			assert.Equal(t, want.Version, got[i].Version)
			assert.Equal(t, want.EventType, got[i].EventType)
			assert.WithinDuration(t, want.OccurredAt, got[i].OccurredAt, time.Microsecond, "occurred_at is kept")
			assert.WithinDuration(
				t,
				want.RecordedAt,
				got[i].RecordedAt,
				time.Microsecond,
				"recorded_at is kept, not replaced by now",
			)

			// The store may rewrite the JSON text (PostgreSQL jsonb does), but never its meaning.
			wantHash, err := eventsourcing.CanonicalHash(want)
			require.NoError(t, err)

			gotHash, err := eventsourcing.CanonicalHash(got[i])
			require.NoError(t, err)

			assert.Equal(t, wantHash, gotHash, "event %d must keep its canonical hash", i)
		}

		assert.Equal(t, "alice", got[0].Metadata["actor"])
		assert.Contains(t, got[0].Metadata, eventsourcing.OriginMetadataKey, "metadata is stored as given")

		elsewhere, _, err := b.Transfer.ReadIncident(t.Context(), uuid.New(), nil, 100)
		require.NoError(t, err)
		assert.Empty(t, elsewhere)
	})

	t.Run("AppendReplicated_ZeroRecordedAtUsesTheStoresClock", func(t *testing.T) {
		b := f(t)
		if b.Transfer == nil {
			t.Skip("backend has no event transfer store")
		}

		incident := uuid.New()
		event := replicated(uuid.New(), 1, "widgetCreated", `{"Name":"x"}`, time.Now().UTC(), time.Time{})
		appendReplicated(t, b, incident, []eventsourcing.Event{event})

		got, _, err := b.Transfer.ReadIncident(t.Context(), incident, nil, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.WithinDuration(t, time.Now(), got[0].RecordedAt, time.Minute)
	})

	t.Run("AppendReplicated_ConflictsOnAnExistingVersionAndLeavesNothingBehind", func(t *testing.T) {
		b := f(t)
		if b.Transfer == nil {
			t.Skip("backend has no event transfer store")
		}

		incident := uuid.New()
		s1, s2 := uuid.New(), uuid.New()
		now := time.Now().UTC().Truncate(time.Microsecond)

		appendReplicated(t, b, incident, []eventsourcing.Event{
			replicated(s1, 1, "widgetCreated", `{"Name":"one"}`, now, now),
		})

		// The batch starts with a new stream, then repeats version 1 of s1.
		err := b.Transactor.WithinTx(t.Context(), func(ctx context.Context) error {
			_, err := b.Transfer.AppendReplicated(ctx, incident, []eventsourcing.Event{
				replicated(s2, 1, "widgetCreated", `{"Name":"two"}`, now, now),
				replicated(s1, 1, "widgetCreated", `{"Name":"one"}`, now, now),
			})

			return err
		})
		require.Error(t, err)
		require.ErrorIs(t, err, shared.ErrConflict)

		got, _, err := b.Transfer.ReadIncident(t.Context(), incident, nil, 100)
		require.NoError(t, err)
		assert.Equal(t, []string{"one"}, payloadNames(t, got), "the failed batch wrote nothing")
	})

	t.Run("AppendReplicated_StreamsContinueAsNormalAggregates", func(t *testing.T) {
		b := f(t)
		if b.Transfer == nil {
			t.Skip("backend has no event transfer store")
		}

		incident, id := uuid.New(), uuid.New()
		now := time.Now().UTC().Truncate(time.Microsecond)

		// Two batches for one stream, as an import in several steps would write them.
		appendReplicated(t, b, incident, []eventsourcing.Event{
			replicated(id, 1, "widgetCreated", `{"Name":"one"}`, now, now),
		})
		appendReplicated(t, b, incident, []eventsourcing.Event{
			replicated(id, 2, "widgetRenamed", `{"Name":"two"}`, now, now),
		})

		a := loadOwned(t, b, id, incident)
		assert.Equal(t, "two", a.Name)
		assert.Equal(t, 2, a.Root().Version())

		trackWidget(a, widgetRenamed{Name: "three"})
		appendAll(t, b, a)

		got, _, err := b.Transfer.ReadIncident(t.Context(), incident, nil, 100)
		require.NoError(t, err)
		assert.Equal(t, []string{"one", "two", "three"}, payloadNames(t, got))
		assert.Equal(t, []int{1, 2, 3}, versions(got))

		// The projector reads the global log, so it must see replicated events too.
		all, _, err := b.Store.Read(t.Context(), nil, 100)
		require.NoError(t, err)
		assert.Len(t, all, 3)
	})

	t.Run("AppendReplicated_RandomJSONKeepsItsCanonicalHash", func(t *testing.T) {
		b := f(t)
		if b.Transfer == nil {
			t.Skip("backend has no event transfer store")
		}

		// PostgreSQL rewrites JSON (key order, whitespace, number forms) when it stores jsonb and
		// SQLite does not, so the canonical hash is what must stay the same on every backend.
		incident := uuid.New()
		rng := rand.New(rand.NewPCG(1, 2)) // #nosec G404 -- deterministic test data
		now := time.Now().UTC().Truncate(time.Microsecond)

		const count = 400

		events := make([]eventsourcing.Event, 0, count)
		want := make(map[uuid.UUID]eventsourcing.Hash, count)

		for range count {
			raw, err := json.Marshal(map[string]any{"value": randomJSON(rng, 0)}, jsontext.Multiline(rng.IntN(2) == 0))
			require.NoError(t, err)

			event := replicated(uuid.New(), 1, "widgetCreated", string(raw), now, now)

			hash, err := eventsourcing.CanonicalHash(event)
			require.NoError(t, err)

			want[event.StreamID] = hash

			events = append(events, event)
		}

		appendReplicated(t, b, incident, events)

		got, _, err := b.Transfer.ReadIncident(t.Context(), incident, nil, count+10)
		require.NoError(t, err)
		require.Len(t, got, count)

		for _, e := range got {
			hash, err := eventsourcing.CanonicalHash(e)
			require.NoError(t, err)
			assert.Equal(t, want[e.StreamID], hash, "stream %s changed its canonical hash in the store", e.StreamID)
		}
	})

	t.Run("MessageCounter_SeedRaisesButNeverLowersTheCounter", func(t *testing.T) {
		b := f(t)
		if b.Counter == nil {
			t.Skip("backend has no message counter")
		}

		incident := shared.IncidentID(uuid.New())

		inTx := func(fn func(ctx context.Context) error) {
			t.Helper()
			require.NoError(t, b.Transactor.WithinTx(t.Context(), fn))
		}

		next := func() int {
			t.Helper()

			var n int

			inTx(func(ctx context.Context) error {
				var err error

				n, err = b.Counter.Next(ctx, incident)

				return err
			})

			return n
		}

		seed := func(last int) {
			t.Helper()
			inTx(func(ctx context.Context) error { return b.Counter.Seed(ctx, incident, last) })
		}

		seed(5)
		assert.Equal(t, 6, next(), "the number after the seed")

		seed(3)
		assert.Equal(t, 7, next(), "a lower seed never lowers the counter")

		seed(20)
		assert.Equal(t, 21, next())

		fresh := shared.IncidentID(uuid.New())

		inTx(func(ctx context.Context) error { return b.Counter.Seed(ctx, fresh, 0) })
		inTx(func(ctx context.Context) error {
			n, err := b.Counter.Next(ctx, fresh)
			assert.Equal(t, 1, n)

			return err
		})
	})
}

func appendAll(t *testing.T, b *Backend, a eventsourcing.Aggregate) {
	t.Helper()

	require.NoError(t, b.Transactor.WithinTx(t.Context(), func(ctx context.Context) error {
		_, err := b.Store.Append(ctx, a)

		return err
	}))
}

func appendReplicated(t *testing.T, b *Backend, incident uuid.UUID, events []eventsourcing.Event) {
	t.Helper()

	require.NoError(t, b.Transactor.WithinTx(t.Context(), func(ctx context.Context) error {
		_, err := b.Transfer.AppendReplicated(ctx, incident, events)

		return err
	}))
}

// loadOwned replays an ownedWidget stream into a fresh aggregate.
func loadOwned(t *testing.T, b *Backend, id, incident uuid.UUID) *ownedWidget {
	t.Helper()

	events, err := b.Store.Load(t.Context(), "OwnedWidget", id)
	require.NoError(t, err)
	require.NotEmpty(t, events)

	a := newOwnedWidget(id, incident)
	for _, e := range events {
		require.NoError(t, eventsourcing.Apply(a, e))
	}

	return a
}

func replicated(
	stream uuid.UUID, version int, eventType, data string, occurred, recorded time.Time,
) eventsourcing.Event {
	return eventsourcing.Event{
		StreamType: "OwnedWidget",
		StreamID:   stream,
		Version:    version,
		EventType:  eventType,
		Data:       jsontext.Value(data),
		Metadata:   map[string]any{"actor": "system"},
		OccurredAt: occurred,
		RecordedAt: recorded,
	}
}

func payloadNames(t *testing.T, events []eventsourcing.Event) []string {
	t.Helper()

	names := make([]string, 0, len(events))

	for _, e := range events {
		var payload struct{ Name string }

		raw, ok := e.Data.(jsontext.Value)
		require.True(t, ok, "stores return payloads as raw JSON")
		require.NoError(t, json.Unmarshal(raw, &payload))

		names = append(names, payload.Name)
	}

	return names
}

func versions(events []eventsourcing.Event) []int {
	out := make([]int, 0, len(events))
	for _, e := range events {
		out = append(out, e.Version)
	}

	return out
}

// randomJSON builds a random JSON value: nested objects and arrays of strings with escapes
// and non-ASCII text, integers and fractions in many forms, booleans and null. It avoids
// U+0000, which PostgreSQL cannot store in jsonb.
func randomJSON(rng *rand.Rand, depth int) any {
	const letters = "abcdefghijklmnopqrstuvwxyz"

	numbers := []float64{0, 1, -1, 0.1, 2.5, 100, 1e21, 1e-7, 123456789.123, -0.000123, 4503599627370496}
	words := []string{
		"",
		"a",
		"Hochwasser",
		"Zürich",
		"über/under",
		"line\nbreak",
		"quote\"d",
		"tab\t",
		"日本語",
		"😀",
		"<&>",
	}

	kinds := 7
	if depth >= 3 {
		kinds = 5
	}

	switch rng.IntN(kinds) {
	case 0:
		return words[rng.IntN(len(words))]
	case 1:
		return numbers[rng.IntN(len(numbers))]
	case 2:
		return rng.IntN(1_000_000)
	case 3:
		return rng.IntN(2) == 0
	case 4:
		return nil
	case 5:
		list := make([]any, rng.IntN(4))
		for i := range list {
			list[i] = randomJSON(rng, depth+1)
		}

		return list
	default:
		object := make(map[string]any, 4)

		for range rng.IntN(5) {
			object[words[rng.IntN(len(words))]+letters[rng.IntN(len(letters)):][:1]] = randomJSON(rng, depth+1)
		}

		return object
	}
}
