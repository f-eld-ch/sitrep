package transform_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	_ "time/tzdata"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog"
	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog/catalogtest"
	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog/transform"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

var (
	oldIncident = shared.IncidentID(uuid.MustParse("aaaaaaaa-0000-4000-8000-000000000001"))
	newIncident = shared.IncidentID(uuid.MustParse("bbbbbbbb-0000-4000-8000-000000000002"))
	uuidPattern = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
)

// sampleEvent returns a fully populated event of every registered type, as the filler
// builds it.
func sampleEvent(t *testing.T, key eventcatalog.Key) eventsourcing.Event {
	t.Helper()

	payload := catalogtest.Fill(eventcatalog.EventTypes()[key]).Interface()

	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	// A storage key has a shape of its own that the filler cannot invent.
	if key.EventType == "AttachmentAdded" {
		var members map[string]any
		require.NoError(t, json.Unmarshal(raw, &members))

		members["storageKey"] = "incidents/" + uuid.UUID(oldIncident).String() + "/" + members["attachmentId"].(string)

		raw, err = json.Marshal(members)
		require.NoError(t, err)
	}

	return eventsourcing.Event{
		StreamType: key.StreamType,
		StreamID:   uuid.NewSHA1(uuid.NameSpaceOID, []byte(key.String())),
		Version:    1,
		EventType:  key.EventType,
		Data:       jsontext.Value(raw),
		Metadata:   map[string]any{"actor": "alice"},
		OccurredAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		RecordedAt: time.Date(2026, 1, 2, 3, 4, 6, 0, time.UTC),
	}
}

func transferableKeys() []eventcatalog.Key {
	var keys []eventcatalog.Key

	for _, key := range eventcatalog.Keys() {
		if eventcatalog.Transferable(key.StreamType) {
			keys = append(keys, key)
		}
	}

	return keys
}

func payloadString(e eventsourcing.Event) string { return string(e.Data.(jsontext.Value)) }

func TestRekey_NoOldIdentifierSurvivesInAnyEventType(t *testing.T) {
	t.Parallel()

	rekeyer := transform.NewRekeyer(oldIncident, newIncident)
	mapping := map[string]string{}

	for _, key := range transferableKeys() {
		t.Run(key.String(), func(t *testing.T) {
			event := sampleEvent(t, key)

			rekeyed, err := rekeyer.Event(event)
			require.NoError(t, err)

			before := uuidPattern.FindAllString(payloadString(event), -1)
			after := payloadString(rekeyed)

			kept := ""
			if key == (eventcatalog.Key{StreamType: "Incident", EventType: "ParentLinked"}) {
				kept = "parentId"
			}

			for _, old := range before {
				if kept != "" && strings.Contains(payloadString(event), `"`+kept+`":"`+old+`"`) {
					assert.Contains(t, after, old, "%s points outside the incident and must stay", kept)

					continue
				}

				assert.NotContains(t, after, old, "an old identifier survived in %s", key)
			}

			// The same old identifier always maps to the same new one, and distinct ones stay distinct.
			for _, old := range before {
				mapped := rekeyer.MapID(uuid.MustParse(old)).String()
				if previous, ok := mapping[old]; ok {
					assert.Equal(t, previous, mapped)
				}

				mapping[old] = mapped
			}

			assert.Equal(t, rekeyer.MapID(event.StreamID), rekeyed.StreamID)
			assert.Equal(t, event.Version, rekeyed.Version)
			assert.Equal(t, event.OccurredAt, rekeyed.OccurredAt, "Rekey does not touch times")
			assert.Equal(t, "alice", rekeyed.Metadata["actor"])

			// The result is still a valid event of its type.
			aggregate, ok := eventcatalog.NewAggregate(key.StreamType, rekeyed.StreamID)
			require.True(t, ok)
			require.NoError(t, eventsourcing.Apply(aggregate, rekeyed))
		})
	}

	seen := map[string]string{}

	for old, mapped := range mapping {
		if other, ok := seen[mapped]; ok {
			t.Errorf("%s and %s both map to %s", old, other, mapped)
		}

		seen[mapped] = old
	}
}

func TestRekey_IsDeterministicSoARetryContinuesWhereItStopped(t *testing.T) {
	t.Parallel()

	event := sampleEvent(t, eventcatalog.Key{StreamType: "Message", EventType: "Triaged"})

	first, err := transform.NewRekeyer(oldIncident, newIncident).Event(event)
	require.NoError(t, err)

	second, err := transform.NewRekeyer(oldIncident, newIncident).Event(event)
	require.NoError(t, err)

	assert.Equal(t, payloadString(first), payloadString(second))
	assert.Equal(t, first.StreamID, second.StreamID)

	other, err := transform.NewRekeyer(oldIncident, shared.IncidentID(uuid.New())).Event(event)
	require.NoError(t, err)
	assert.NotEqual(t, payloadString(first), payloadString(other), "a different target gives different IDs")
}

func TestRekey_TheIncidentAndItsMessageMapDivisionKeepTheirDerivation(t *testing.T) {
	t.Parallel()

	rekeyer := transform.NewRekeyer(oldIncident, newIncident)

	assert.Equal(t, uuid.UUID(newIncident), rekeyer.MapID(uuid.UUID(oldIncident)))
	assert.Equal(t, uuid.UUID(incident.MessageMapDivisionID(newIncident)),
		rekeyer.MapID(uuid.UUID(incident.MessageMapDivisionID(oldIncident))),
		"a copied incident looks like one opened with the new ID")
	assert.Equal(t, uuid.Nil, rekeyer.MapID(uuid.Nil))

	division := incident.MessageMapDivisionID(oldIncident)
	event := eventsourcing.Event{
		StreamType: "Incident",
		StreamID:   uuid.UUID(oldIncident),
		Version:    1,
		EventType:  "DivisionAdded",
		Data: jsontext.Value(fmt.Sprintf(
			`{"division":{"id":%q,"name":"Nachrichtenkarte","kind":"MESSAGE_MAP"}}`, division.String())),
	}

	got, err := rekeyer.Event(event)
	require.NoError(t, err)

	assert.Equal(t, uuid.UUID(newIncident), got.StreamID)
	assert.Contains(t, payloadString(got), incident.MessageMapDivisionID(newIncident).String())
}

func TestRekey_MovesTheStorageKeyOfAnAttachment(t *testing.T) {
	t.Parallel()

	rekeyer := transform.NewRekeyer(oldIncident, newIncident)
	attachment := uuid.MustParse("cccccccc-0000-4000-8000-000000000003")

	event := eventsourcing.Event{
		StreamType: "Message",
		StreamID:   uuid.New(),
		Version:    2,
		EventType:  "AttachmentAdded",
		Data: jsontext.Value(fmt.Sprintf(
			`{"attachmentId":%q,"filename":"a.png","contentType":"image/png","size":3,"checksum":"sha256:00","storageKey":"incidents/%s/%s","uploaderSub":"alice"}`,
			attachment,
			uuid.UUID(oldIncident),
			attachment,
		)),
	}

	got, err := rekeyer.Event(event)
	require.NoError(t, err)

	want := "incidents/" + uuid.UUID(newIncident).String() + "/" + rekeyer.MapID(attachment).String()
	assert.Contains(t, payloadString(got), `"storageKey":"`+want+`"`)
	assert.Contains(t, payloadString(got), `"attachmentId":"`+rekeyer.MapID(attachment).String()+`"`,
		"the attachment ID and the key must agree")

	for _, bad := range []string{"", "somewhere/else", "incidents/not-a-uuid/" + attachment.String(), "incidents/" + uuid.NewString()} {
		event.Data = jsontext.Value(fmt.Sprintf(`{"attachmentId":%q,"storageKey":%q}`, attachment, bad))
		_, err := rekeyer.Event(event)
		require.Error(t, err, "storage key %q", bad)
	}
}

func TestRekey_RefusesMembersThisVersionDoesNotKnow(t *testing.T) {
	t.Parallel()

	event := sampleEvent(t, eventcatalog.Key{StreamType: "Message", EventType: "Corrected"})
	event.Data = jsontext.Value(`{"content":"x","fromTheFuture":true}`)

	_, err := transform.NewRekeyer(oldIncident, newIncident).Event(event)
	require.Error(t, err, "a copy must not silently drop fields written by a newer version")

	event.EventType = "Invented"
	_, err = transform.NewRekeyer(oldIncident, newIncident).Event(event)
	require.Error(t, err)
}

// timesIn returns every string in a decoded JSON document that is an RFC 3339 time.
func timesIn(v any, out *[]time.Time) {
	switch x := v.(type) {
	case string:
		if parsed, err := time.Parse(time.RFC3339Nano, x); err == nil {
			*out = append(*out, parsed)
		}
	case []any:
		for _, e := range x {
			timesIn(e, out)
		}
	case map[string]any:
		for _, e := range x {
			timesIn(e, out)
		}
	}
}

func decoded(t *testing.T, e eventsourcing.Event) any {
	t.Helper()

	var v any
	require.NoError(t, json.Unmarshal(e.Data.(jsontext.Value), &v))

	return v
}

func TestRetime_ShiftsEveryTimeInEveryEventType(t *testing.T) {
	t.Parallel()

	const delta = 72*time.Hour + 17*time.Minute

	retimer := transform.NewRetimer(transform.ShiftExact(delta))

	timeless := 0

	for _, key := range transferableKeys() {
		t.Run(key.String(), func(t *testing.T) {
			event := sampleEvent(t, key)

			shifted, err := retimer.Event(event)
			require.NoError(t, err)

			assert.Equal(t, event.OccurredAt.Add(delta), shifted.OccurredAt)
			assert.Equal(t, event.RecordedAt.Add(delta), shifted.RecordedAt)
			assert.Equal(t, event.StreamID, shifted.StreamID, "Retime does not touch identifiers")

			var before, after []time.Time
			timesIn(decoded(t, event), &before)
			timesIn(decoded(t, shifted), &after)

			require.Len(t, after, len(before))

			if len(before) == 0 {
				timeless++
			}

			// Every time moved by exactly delta, none was missed, and the rest is unchanged.
			assert.ElementsMatch(t, shiftAll(before, delta), after, "every time in %s must move by %s", key, delta)
			assert.Equal(t, stripTimes(decoded(t, event)), stripTimes(decoded(t, shifted)))
		})
	}

	assert.Less(t, timeless, len(transferableKeys()), "some event types carry times")
}

func shiftAll(times []time.Time, d time.Duration) []time.Time {
	out := make([]time.Time, len(times))
	for i, t := range times {
		out[i] = t.Add(d)
	}

	return out
}

// stripTimes blanks every time string so that what remains can be compared for equality.
func stripTimes(v any) any {
	switch x := v.(type) {
	case string:
		if _, err := time.Parse(time.RFC3339Nano, x); err == nil {
			return "<time>"
		}

		return x
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = stripTimes(e)
		}

		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = stripTimes(e)
		}

		return out
	default:
		return v
	}
}

func TestRetime_KeepsOrderAndDistances(t *testing.T) {
	t.Parallel()

	retimer := transform.NewRetimer(transform.ShiftExact(-24 * time.Hour * 30))

	a := sampleEvent(t, eventcatalog.Key{StreamType: "Message", EventType: "Recorded"})
	b := a
	b.OccurredAt = a.OccurredAt.Add(90 * time.Minute)

	shiftedA, err := retimer.Event(a)
	require.NoError(t, err)

	shiftedB, err := retimer.Event(b)
	require.NoError(t, err)

	assert.Equal(t, 90*time.Minute, shiftedB.OccurredAt.Sub(shiftedA.OccurredAt))
}

func TestRetime_LeavesUnsetTimesUnset(t *testing.T) {
	t.Parallel()

	retimer := transform.NewRetimer(transform.ShiftExact(time.Hour))

	event := eventsourcing.Event{
		StreamType: "Message", StreamID: uuid.New(), Version: 1, EventType: "Corrected",
		Data: jsontext.Value(`{"content":"x","time":null,"editorSub":"bob"}`),
	}

	shifted, err := retimer.Event(event)
	require.NoError(t, err)

	assert.True(t, shifted.OccurredAt.IsZero())
	assert.NotContains(t, payloadString(shifted), "0001")
	assert.Contains(t, payloadString(shifted), `"content":"x"`)
}

func TestShiftDays_KeepsTheClockTimeAcrossDaylightSavingTime(t *testing.T) {
	t.Parallel()

	zurich, err := time.LoadLocation("Europe/Zurich")
	require.NoError(t, err)

	// 25 March 2026, 14:30 in Zurich (CET); summer time starts on 29 March.
	before := time.Date(2026, 3, 25, 14, 30, 0, 0, zurich)

	shifted := transform.ShiftDays(7, zurich)(before.UTC()).In(zurich)

	assert.Equal(t, 14, shifted.Hour(), "the wall clock stays at 14:30")
	assert.Equal(t, 30, shifted.Minute())
	assert.Equal(t, 1, shifted.Day())
	assert.Equal(t, time.April, shifted.Month())

	exact := transform.ShiftExact(7 * 24 * time.Hour)(before.UTC()).In(zurich)
	assert.Equal(t, 15, exact.Hour(), "an exact shift moves the wall clock by an hour")
}

func TestCalendarDaysAndBounds(t *testing.T) {
	t.Parallel()

	zurich, err := time.LoadLocation("Europe/Zurich")
	require.NoError(t, err)

	late := time.Date(2026, 3, 25, 23, 50, 0, 0, zurich)
	next := time.Date(2026, 4, 2, 0, 10, 0, 0, zurich)

	assert.Equal(
		t,
		8,
		transform.CalendarDays(late, next, zurich),
		"dates, not 24-hour periods: 8 days though 7 days and 20 minutes pass",
	)
	assert.Equal(t, -8, transform.CalendarDays(next, late, zurich))
	assert.Equal(t, 0, transform.CalendarDays(late, late.Add(time.Minute), zurich))

	events := []eventsourcing.Event{
		{OccurredAt: late}, {OccurredAt: late.Add(-time.Hour)}, {OccurredAt: late.Add(2 * time.Hour)},
	}
	first, last := transform.Bounds(events)
	assert.Equal(t, late.Add(-time.Hour), first)
	assert.Equal(t, late.Add(2*time.Hour), last)

	first, last = transform.Bounds(nil)
	assert.True(t, first.IsZero() && last.IsZero())
}
