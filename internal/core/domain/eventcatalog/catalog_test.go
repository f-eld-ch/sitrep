package eventcatalog_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog"
	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog/catalogtest"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// update rewrites the frozen files in testdata. A change to them is a change to what
// servers persist, replicate and export, so it must be reviewed on purpose.
var update = flag.Bool("update", false, "rewrite the frozen event schema and golden events in testdata")

const (
	schemaFile = "testdata/event-schema.json"
	goldenFile = "testdata/golden-events.json"
)

func marshalFrozen(t *testing.T, v any) []byte {
	t.Helper()

	out, err := json.Marshal(v, json.Deterministic(true), jsontext.WithIndent("  "))
	require.NoError(t, err)

	return append(out, '\n')
}

func currentSchema() map[string][]catalogtest.Field {
	schema := make(map[string][]catalogtest.Field)
	types := eventcatalog.EventTypes()

	for _, key := range eventcatalog.Keys() {
		schema[key.String()] = catalogtest.Describe(types[key])
	}

	return schema
}

func TestCatalog_ListsEveryAggregate(t *testing.T) {
	t.Parallel()

	assert.Equal(
		t,
		[]string{
			"AccessGroup",
			"Feature",
			"GlobalAccess",
			"Incident",
			"IncidentAccess",
			"IncidentTransfer",
			"InstanceIdentity",
			"Layer",
			"Message",
			"Resource",
			"Schadenplatz",
		},
		eventcatalog.StreamTypes(),
	)

	for _, streamType := range eventcatalog.StreamTypes() {
		a, ok := eventcatalog.NewAggregate(streamType, uuid.New())
		require.True(t, ok, streamType)
		assert.Equal(t, streamType, a.AggregateType())
	}

	_, ok := eventcatalog.NewAggregate("Widget", uuid.New())
	assert.False(t, ok)
}

func TestCatalog_OnlyIncidentContentIsTransferable(t *testing.T) {
	t.Parallel()

	for _, streamType := range []string{"Incident", "Message", "Layer", "Feature", "Schadenplatz", "Resource"} {
		assert.True(t, eventcatalog.Transferable(streamType), streamType)
	}

	for _, streamType := range []string{"IncidentAccess", "GlobalAccess", "AccessGroup", "IncidentTransfer", "InstanceIdentity", "Widget"} {
		assert.False(t, eventcatalog.Transferable(streamType), streamType)
	}
}

func TestCatalog_EveryEventTypeIsKeyedByStreamAndName(t *testing.T) {
	t.Parallel()

	keys := eventcatalog.Keys()
	require.NotEmpty(t, keys)

	// Names such as Imported repeat across aggregates; the pair stays unique.
	names := make(map[string]int)
	for _, k := range keys {
		names[k.EventType]++
	}

	assert.Greater(t, names["Imported"], 1)
	assert.True(
		t,
		slices.IsSortedFunc(keys, func(a, b eventcatalog.Key) int { return strings.Compare(a.String(), b.String()) }),
	)
}

// TestEventSchemaSnapshot freezes the persisted shape of every event. Events are stored
// forever and replayed on every rebuild, copied between servers, and exported, so a
// removed, renamed or retyped member would break old data. Only additions pass review.
func TestEventSchemaSnapshot(t *testing.T) {
	t.Parallel()

	current := currentSchema()

	if *update {
		require.NoError(t, os.MkdirAll(filepath.Dir(schemaFile), 0o750))
		require.NoError(t, os.WriteFile(schemaFile, marshalFrozen(t, current), 0o600))

		return
	}

	raw, err := os.ReadFile(schemaFile)
	require.NoError(t, err, "run: go test ./internal/core/domain/eventcatalog -update")

	var frozen map[string][]catalogtest.Field
	require.NoError(t, json.Unmarshal(raw, &frozen))

	report := catalogtest.Compare(frozen, current)

	assert.Empty(t, report.Breaking,
		"events are persisted forever: removing, renaming or retyping a member breaks old data. "+
			"Add a new member instead (and keep reading the old one).")
	assert.Empty(
		t,
		report.Additive,
		"the persisted shape of events changed. Review it, then run: go test ./internal/core/domain/eventcatalog -update",
	)
}

// TestInt64MembersAreSmall guards the canonical form: JCS treats numbers as doubles, so
// an event member that can hold an integer above 2^53 would lose precision when hashed.
// Every 64-bit integer member must be listed with the reason its values stay small.
func TestInt64MembersAreSmall(t *testing.T) {
	t.Parallel()

	// Member paths use the persisted JSON names. A trailing dot allows a whole object.
	allowed := map[string]string{
		"Incident/ReviewSummarised.summary.":         "review counts and millisecond durations of one incident",
		"Message/AttachmentAdded.size":               "attachment sizes are limited to 25 MiB",
		"IncidentTransfer/ImportedFrom.shiftSeconds": "a time shift is a few years of seconds at most",
		"Message/Recorded.number":                    "message numbers count up from 1 per incident",
		"Message/Imported.number":                    "message numbers count up from 1 per incident",
		"Resource/Alerted.personnelCount":            "head counts of people",
		"Resource/PersonnelCountUpdated.count":       "head counts of people",
		"Schadenplatz/CasualtiesRecorded.deltas.":    "casualty counts at one damage site",
	}

	isAllowed := func(member string) bool {
		for prefix := range allowed {
			if member == prefix || (strings.HasSuffix(prefix, ".") && strings.HasPrefix(member, prefix)) {
				return true
			}
		}

		return false
	}

	wide := map[string]bool{"int": true, "int64": true, "uint": true, "uint64": true, "uintptr": true}

	var found []string

	var walk func(path string, fields []catalogtest.Field)

	walk = func(path string, fields []catalogtest.Field) {
		for _, f := range fields {
			base := strings.TrimLeft(f.Type, "[]*")
			base, _, _ = strings.Cut(base, ":")

			if wide[base] || strings.HasSuffix(f.Type, "duration") {
				found = append(found, path+"."+f.Name)
			}

			walk(path+"."+f.Name, f.Fields)
		}
	}

	for key, fields := range currentSchema() {
		walk(key, fields)
	}

	for _, member := range found {
		assert.True(t, isAllowed(member),
			"%s can hold a 64-bit integer. JCS hashes numbers as doubles, so values above 2^53 lose precision. "+
				"Use a smaller type, or add it to this list with the reason its values stay small.", member)
	}
}

func goldenEvents(t *testing.T) map[string]jsontext.Value {
	t.Helper()

	golden := make(map[string]jsontext.Value)
	types := eventcatalog.EventTypes()

	for _, key := range eventcatalog.Keys() {
		raw, err := json.Marshal(catalogtest.Fill(types[key]).Interface())
		require.NoError(t, err)

		value := jsontext.Value(raw)
		require.NoError(t, value.Canonicalize())

		golden[key.String()] = value
	}

	return golden
}

// TestGoldenEvents keeps one fully populated sample per event type. Old samples must keep
// decoding into today's structs, re-encode to the same canonical JSON, and replay on a
// fresh aggregate.
func TestGoldenEvents(t *testing.T) {
	t.Parallel()

	if *update {
		require.NoError(t, os.MkdirAll(filepath.Dir(goldenFile), 0o750))
		require.NoError(t, os.WriteFile(goldenFile, marshalFrozen(t, goldenEvents(t)), 0o600))

		return
	}

	raw, err := os.ReadFile(goldenFile)
	require.NoError(t, err, "run: go test ./internal/core/domain/eventcatalog -update")

	var golden map[string]jsontext.Value
	require.NoError(t, json.Unmarshal(raw, &golden))

	for _, key := range eventcatalog.Keys() {
		sample, ok := golden[key.String()]
		require.True(t, ok, "no golden sample for %s: run go test ./internal/core/domain/eventcatalog -update", key)

		t.Run(key.String(), func(t *testing.T) {
			t.Parallel()

			decoded, err := eventcatalog.Decode(key, sample, true)
			require.NoError(t, err)

			again, err := json.Marshal(decoded)
			require.NoError(t, err)

			canonical := jsontext.Value(again)
			require.NoError(t, canonical.Canonicalize())

			want := slices.Clone(sample)
			require.NoError(t, want.Canonicalize())
			assert.JSONEq(t, string(want), string(canonical), "the sample must round-trip unchanged")

			id := uuid.New()
			aggregate, ok := eventcatalog.NewAggregate(key.StreamType, id)
			require.True(t, ok)

			require.NoError(t, eventsourcing.Apply(aggregate, eventsourcing.Event{
				StreamType: key.StreamType,
				StreamID:   id,
				Version:    1,
				EventType:  key.EventType,
				Data:       sample,
			}), "the sample must replay on a fresh aggregate")
		})
	}

	assert.Len(t, golden, len(eventcatalog.Keys()), "golden samples exist for event types that were removed")
}

func TestEventTypes_ReturnsACopy(t *testing.T) {
	first := eventcatalog.EventTypes()
	n := len(first)
	require.NotZero(t, n)

	clear(first)

	assert.Len(t, eventcatalog.EventTypes(), n, "changing the result must not change the catalog")
}
