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

func TestShiftWholeDays_MovesByExactDaysInUTC(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 3, 25, 13, 30, 0, 0, time.UTC)

	assert.Equal(t, at.Add(7*24*time.Hour), transform.ShiftWholeDays(7)(at))
	assert.Equal(t, at.Add(-3*24*time.Hour), transform.ShiftWholeDays(-3)(at))
	assert.Equal(t, at, transform.ShiftWholeDays(0)(at))
}

// A shift that works on the wall clock of a time zone reverses entries in the hour that a daylight
// saving change repeats or skips. A shift by whole UTC days cannot: it adds the same amount to
// every time.
func TestShiftWholeDays_KeepsTheOrderAndTheDistanceAcrossDaylightSavingChanges(t *testing.T) {
	t.Parallel()

	pairs := map[string][2]time.Time{
		// Clocks go back in Europe/Zurich on 25 October 2026 at 01:00 UTC: 02:50 CEST, then 02:10 CET.
		"autumn, the repeated hour": {
			time.Date(2026, 10, 25, 0, 50, 0, 0, time.UTC), time.Date(2026, 10, 25, 1, 10, 0, 0, time.UTC),
		},
		// Clocks go forward on 29 March 2026 at 01:00 UTC; 02:30 local does not exist.
		"spring, the skipped hour": {
			time.Date(2026, 3, 29, 0, 50, 0, 0, time.UTC), time.Date(2026, 3, 29, 1, 10, 0, 0, time.UTC),
		},
	}

	for name, pair := range pairs {
		for _, days := range []int{-370, -1, 1, 8, 365} {
			shift := transform.ShiftWholeDays(days)
			first, second := shift(pair[0]), shift(pair[1])

			assert.True(t, first.Before(second), "%s, %d days: order is kept", name, days)
			assert.Equal(t, pair[1].Sub(pair[0]), second.Sub(first), "%s, %d days: the distance is kept", name, days)
		}
	}
}

func TestWholeDays_RoundsDownSoTheEntryNeverLandsAfterTheTarget(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 25, 22, 0, 0, 0, time.UTC)

	cases := map[string]struct {
		to   time.Time
		want int
	}{
		"exactly a week":              {from.Add(7 * 24 * time.Hour), 7},
		"a week and a bit":            {from.Add(7*24*time.Hour + 5*time.Hour), 7},
		"a week less a minute":        {from.Add(7*24*time.Hour - time.Minute), 6},
		"the same time":               {from, 0},
		"later the same day":          {from.Add(time.Hour), 0},
		"a week back":                 {from.Add(-7 * 24 * time.Hour), -7},
		"a week back and a bit":       {from.Add(-7*24*time.Hour - time.Minute), -8},
		"a minute back":               {from.Add(-time.Minute), -1},
		"10:00 today for 22:00 entry": {time.Date(2026, 4, 2, 10, 0, 0, 0, time.UTC), 7},
	}

	for name, tc := range cases {
		got := transform.WholeDays(from, tc.to)
		assert.Equal(t, tc.want, got, name)

		// Moved by that many days, the entry lands at or before the target, and less than a day before it.
		landed := transform.ShiftWholeDays(got)(from)
		assert.False(t, landed.After(tc.to), "%s: never after the target", name)
		assert.Less(t, tc.to.Sub(landed), 24*time.Hour, "%s: as close as whole days get", name)
	}
}

func TestBounds(t *testing.T) {
	t.Parallel()

	late := time.Date(2026, 3, 25, 23, 50, 0, 0, time.UTC)

	events := []eventsourcing.Event{
		{OccurredAt: late}, {OccurredAt: late.Add(-time.Hour)}, {OccurredAt: late.Add(2 * time.Hour)},
	}
	first, last := transform.Bounds(events)
	assert.Equal(t, late.Add(-time.Hour), first)
	assert.Equal(t, late.Add(2*time.Hour), last)

	first, last = transform.Bounds(nil)
	assert.True(t, first.IsZero() && last.IsZero())
}
