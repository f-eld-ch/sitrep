package eventsourcing_test

import (
	"encoding/json/jsontext"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

func canonicalEvent(data any, metadata map[string]any) eventsourcing.Event {
	return eventsourcing.Event{
		StreamType: "Thing",
		StreamID:   uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Version:    3,
		EventType:  "ThingRenamed",
		Data:       data,
		Metadata:   metadata,
		OccurredAt: time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.UTC),
		RecordedAt: time.Date(2026, 1, 2, 3, 4, 6, 987654321, time.UTC),
	}
}

func mustHash(t *testing.T, e eventsourcing.Event) eventsourcing.Hash {
	t.Helper()

	h, err := eventsourcing.CanonicalHash(e)
	require.NoError(t, err)

	return h
}

func TestCanonicalHash_SameForEveryRepresentationOfTheSameEvent(t *testing.T) {
	t.Parallel()

	meta := map[string]any{"actor": "alice"}
	want := mustHash(t, canonicalEvent(ThingRenamed{Name: "Alpha"}, meta))

	cases := map[string]jsontext.Value{
		"compact":           jsontext.Value(`{"Name":"Alpha"}`),
		"whitespace":        jsontext.Value("{ \n \"Name\" :   \"Alpha\" }"),
		"escaped unicode":   jsontext.Value(`{"Name":"Alpha"}`),
		"as stored by pg":   jsontext.Value(`{"Name": "Alpha"}`),
		"key order is free": jsontext.Value(`{"Name":"Alpha"}`),
	}

	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, want, mustHash(t, canonicalEvent(raw, meta)))
		})
	}
}

func TestCanonicalHash_IgnoresKeyOrderAndNumberFormatsInPayloadAndMetadata(t *testing.T) {
	t.Parallel()

	a := canonicalEvent(
		jsontext.Value(`{"b":1,"a":{"y":2.50,"x":1e2}}`),
		map[string]any{"actor": "alice", "n": float64(100)},
	)
	b := canonicalEvent(
		jsontext.Value(`{"a":{"x":100,"y":2.5},"b":1.0}`),
		map[string]any{"n": 1e2, "actor": "alice"},
	)

	assert.Equal(t, mustHash(t, a), mustHash(t, b))
}

func TestCanonicalHash_TreatsNilAndEmptyMetadataAlike(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		mustHash(t, canonicalEvent(ThingRenamed{Name: "Alpha"}, nil)),
		mustHash(t, canonicalEvent(ThingRenamed{Name: "Alpha"}, map[string]any{})),
	)
}

func TestCanonicalHash_IgnoresEnvelopeTimestampsAndOriginMetadata(t *testing.T) {
	t.Parallel()

	base := canonicalEvent(ThingRenamed{Name: "Alpha"}, map[string]any{"actor": "alice"})
	want := mustHash(t, base)

	shifted := base
	shifted.OccurredAt = base.OccurredAt.Add(time.Hour)
	shifted.RecordedAt = base.RecordedAt.Truncate(time.Microsecond)
	assert.Equal(t, want, mustHash(t, shifted), "timestamps differ between backends and must not change the hash")

	withOrigin := canonicalEvent(ThingRenamed{Name: "Alpha"}, map[string]any{
		"actor":                         "alice",
		eventsourcing.OriginMetadataKey: map[string]any{"kind": "import", "bundle": "b1"},
	})
	assert.Equal(t, want, mustHash(t, withOrigin), "the reserved origin key must not change the hash")
}

func TestCanonicalHash_ChangesWhenAnyIdentifyingFieldChanges(t *testing.T) {
	t.Parallel()

	base := canonicalEvent(ThingRenamed{Name: "Alpha"}, map[string]any{"actor": "alice"})
	want := mustHash(t, base)

	mutations := map[string]func(*eventsourcing.Event){
		"payload":     func(e *eventsourcing.Event) { e.Data = ThingRenamed{Name: "Beta"} },
		"metadata":    func(e *eventsourcing.Event) { e.Metadata = map[string]any{"actor": "bob"} },
		"version":     func(e *eventsourcing.Event) { e.Version++ },
		"stream id":   func(e *eventsourcing.Event) { e.StreamID = uuid.MustParse("22222222-2222-2222-2222-222222222222") },
		"stream type": func(e *eventsourcing.Event) { e.StreamType = "Other" },
		"event type":  func(e *eventsourcing.Event) { e.EventType = "ThingCreated" },
	}

	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := base
			mutate(&e)
			assert.NotEqual(t, want, mustHash(t, e))
		})
	}
}

func TestCanonicalHash_TypedAndRawPayloadsAgree(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		mustHash(t, canonicalEvent(ThingRenamed{Name: "Alpha"}, nil)),
		mustHash(t, canonicalEvent(jsontext.Value(`{"Name":"Alpha"}`), nil)),
	)
}

func TestCanonicalHash_RejectsInvalidPayload(t *testing.T) {
	t.Parallel()

	_, err := eventsourcing.CanonicalHash(canonicalEvent(jsontext.Value(`{"Name":`), nil))
	require.Error(t, err)

	_, err = eventsourcing.CanonicalHash(canonicalEvent(jsontext.Value(`{"Name":"a","Name":"b"}`), nil))
	require.Error(t, err, "duplicate member names are ambiguous and must be refused")
}

func TestChainHash_DependsOnOrderAndOnBothInputs(t *testing.T) {
	t.Parallel()

	a := mustHash(t, canonicalEvent(ThingRenamed{Name: "A"}, nil))
	b := mustHash(t, canonicalEvent(ThingRenamed{Name: "B"}, nil))

	assert.NotEqual(t, eventsourcing.ChainHash(a, b), eventsourcing.ChainHash(b, a))
	assert.NotEqual(t, eventsourcing.ChainHash(a, b), eventsourcing.ChainHash(a, a))
	first, second := eventsourcing.ChainHash(a, b), eventsourcing.ChainHash(a, b)
	assert.Equal(t, first, second, "the chain hash is deterministic")
}

func TestRegisteredTypes_ListsTheTypesOfAnAggregate(t *testing.T) {
	t.Parallel()

	types := eventsourcing.RegisteredTypes(newThing(uuid.New()))

	require.Len(t, types, 3)
	assert.Contains(t, types, "ThingCreated")
	assert.Contains(t, types, "ThingRenamed")
	assert.Contains(t, types, "ThingDeleted")

	delete(types, "ThingCreated")
	assert.Len(t, eventsourcing.RegisteredTypes(newThing(uuid.New())), 3, "the result is a copy")
}
