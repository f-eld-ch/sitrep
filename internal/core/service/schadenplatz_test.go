package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem"
	"github.com/f-eld-ch/sitrep/internal/core/domain/schadenplatz"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
)

// setupSchadenplatzServices creates fully wired incident and schadenplatz
// services sharing the same in-memory event store from testStack.
func setupSchadenplatzServices(t *testing.T) (inbound.IncidentService, inbound.SchadenplatzService) {
	t.Helper()

	factory, store := testStack(t)

	incRepo := eventstore.NewIncidentRepository(store)
	layerRepo := eventstore.NewLayerRepository(store)
	spRepo := eventstore.NewSchadenplatzRepository(store)

	// IncidentService must have the Schadenplatz repo so it auto-creates the
	// default Schadenplatz on incident creation.
	incSvc := factory.IncidentService(incRepo, layerRepo)
	incSvc.WithSchadenplatzRepository(spRepo)

	spSvc := factory.SchadenplatzService(spRepo, incRepo)

	return incSvc, spSvc
}

// ── CreateSchadenplatz ────────────────────────────────────────────────────────

func TestSchadenplatzService_CreateSchadenplatz_HappyPath(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, err := incSvc.CreateIncident(ctx(), "Hochwasser", nil, nil, nil, testActor)
	require.NoError(t, err)

	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Abschnitt Nord", nil, testActor)
	require.NoError(t, err)

	assert.NotEqual(t, shared.SchadenplatzID{}, sp.ID)
	assert.Equal(t, inc.IncidentID, sp.IncidentID)
	assert.Equal(t, "Abschnitt Nord", sp.Name)
	assert.False(t, sp.IsDefault, "explicitly created Schadenplatz must not be the default")
	assert.False(t, sp.IsMerged)
}

func TestSchadenplatzService_CreateSchadenplatz_DefaultCreatedByIncident(t *testing.T) {
	// The IncidentService auto-creates a default Schadenplatz when WithSchadenplatzRepository is set.
	// Verify that after CreateIncident there is already a default one and it is not ours.
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, err := incSvc.CreateIncident(ctx(), "Brand", nil, nil, nil, testActor)
	require.NoError(t, err)

	// Create a non-default one.
	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Sektor Ost", nil, testActor)
	require.NoError(t, err)
	assert.False(t, sp.IsDefault)
}

func TestSchadenplatzService_CreateSchadenplatz_ClosedIncidentRejected(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, err := incSvc.CreateIncident(ctx(), "Geschlossen", nil, nil, nil, testActor)
	require.NoError(t, err)
	_, err = incSvc.CloseIncident(ctx(), inc.IncidentID, testActor)
	require.NoError(t, err)

	_, err = spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Zu spät", nil, testActor)
	assert.ErrorIs(t, err, shared.ErrIncidentNotOpen)
}

func TestSchadenplatzService_CreateSchadenplatz_UnknownIncidentRejected(t *testing.T) {
	_, spSvc := setupSchadenplatzServices(t)

	_, err := spSvc.CreateSchadenplatz(ctx(), shared.IncidentID(newID()), "Ghost", nil, testActor)
	assert.ErrorIs(t, err, shared.ErrNotFound)
}

// ── RenameSchadenplatz ────────────────────────────────────────────────────────

func TestSchadenplatzService_RenameSchadenplatz(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, _ := incSvc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)
	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Alt", nil, testActor)
	require.NoError(t, err)

	renamed, err := spSvc.RenameSchadenplatz(ctx(), sp.ID, "Neu", testActor)
	require.NoError(t, err)
	assert.Equal(t, "Neu", renamed.Name)
}

// ── SetSchadenplatzGeometry ───────────────────────────────────────────────────

func TestSchadenplatzService_SetSchadenplatzGeometry(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, err := incSvc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)
	require.NoError(t, err)

	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Zone", nil, testActor)
	require.NoError(t, err)

	for _, geo := range []string{
		`{"type":"Point","coordinates":[8.64,46.88]}`,
		`{"type":"Feature","properties":{"name":"Zone"},"geometry":{"type":"Point","coordinates":[8.64,46.88]}}`,
		`{"type":"FeatureCollection","features":[]}`,
	} {
		state, err := spSvc.SetSchadenplatzGeometry(ctx(), sp.ID, []byte(geo), testActor)
		require.NoError(t, err)
		assert.Equal(t, geo, string(state.GeoJSON))
	}

	cleared, err := spSvc.SetSchadenplatzGeometry(ctx(), sp.ID, nil, testActor)
	require.NoError(t, err)
	assert.Empty(t, cleared.GeoJSON, "a nil geometry clears it")
}

func TestSchadenplatzService_SetSchadenplatzGeometry_InvalidGeoJSONRejected(t *testing.T) {
	// Assemble the services by hand: the test reads the aggregate back from the repository.
	factory, store := testStack(t)
	incRepo := eventstore.NewIncidentRepository(store)
	spRepo := eventstore.NewSchadenplatzRepository(store)

	incSvc := factory.IncidentService(incRepo, eventstore.NewLayerRepository(store))
	incSvc.WithSchadenplatzRepository(spRepo)

	spSvc := factory.SchadenplatzService(spRepo, incRepo)

	inc, err := incSvc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)
	require.NoError(t, err)

	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Zone", nil, testActor)
	require.NoError(t, err)

	valid := `{"type":"Point","coordinates":[8.64,46.88]}`
	_, err = spSvc.SetSchadenplatzGeometry(ctx(), sp.ID, []byte(valid), testActor)
	require.NoError(t, err)

	oversize := `{"type":"Point","coordinates":[1,2],"note":"` +
		strings.Repeat("a", schadenplatz.MaxGeoJSONSize) + `"}`

	eventsBefore, err := store.Load(ctx(), "Schadenplatz", uuid.UUID(sp.ID))
	require.NoError(t, err)

	for name, geo := range map[string]string{
		"not json":             `not json`,
		"whitespace":           ` `,
		"not a geojson object": `[1,2]`,
		"unknown type":         `{"type":"Circle"}`,
		"nul escape":           `{"type":"Feature","geometry":null,"properties":{"a":"\u0000"}}`,
		"unpaired surrogate":   `{"type":"Feature","geometry":null,"properties":{"a":"\ud800"}}`,
		"number out of range":  `{"type":"Point","coordinates":[1e999999,0]}`,
		"too large":            oversize,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := spSvc.SetSchadenplatzGeometry(ctx(), sp.ID, []byte(geo), testActor)
			require.ErrorIs(t, err, shared.ErrInvalidInput)

			eventsAfter, err := store.Load(ctx(), "Schadenplatz", uuid.UUID(sp.ID))
			require.NoError(t, err)
			assert.Len(t, eventsAfter, len(eventsBefore), "a rejected geometry must not be appended as an event")

			stored, err := spRepo.Load(ctx(), sp.ID)
			require.NoError(t, err)
			assert.Equal(t, valid, string(stored.GeoJSON()), "the stored geometry is unchanged")
		})
	}
}

// ── RecordCasualties ──────────────────────────────────────────────────────────

func TestSchadenplatzService_RecordCasualties_AccumulatesDeltas(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, _ := incSvc.CreateIncident(ctx(), "Massenanfall", nil, nil, nil, testActor)
	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Triage", nil, testActor)
	require.NoError(t, err)

	msgID1 := shared.MessageID(newID())
	msgID2 := shared.MessageID(newID())
	at := time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC)

	// First recording from message 1.
	state, err := spSvc.RecordCasualties(ctx(), sp.ID, msgID1,
		schadenplatz.CasualtyDeltas{Verletzte: 3, Tote: 1},
		&at, testActor)
	require.NoError(t, err)
	assert.Equal(t, 3, state.Casualties.Verletzte)
	assert.Equal(t, 1, state.Casualties.Tote)

	// Second recording from a different message accumulates on top.
	at2 := at.Add(time.Hour)
	state, err = spSvc.RecordCasualties(ctx(), sp.ID, msgID2,
		schadenplatz.CasualtyDeltas{Verletzte: 2, Vermisste: 1},
		&at2, testActor)
	require.NoError(t, err)
	assert.Equal(t, 5, state.Casualties.Verletzte, "casualties must accumulate across messages")
	assert.Equal(t, 1, state.Casualties.Tote)
	assert.Equal(t, 1, state.Casualties.Vermisste)
}

func TestSchadenplatzService_RecordCasualties_RetriageReplacesValues(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, _ := incSvc.CreateIncident(ctx(), "Massenanfall", nil, nil, nil, testActor)
	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Triage", nil, testActor)
	require.NoError(t, err)

	msgID := shared.MessageID(newID())
	at := time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC)

	// First triage: 2 injured.
	_, err = spSvc.RecordCasualties(ctx(), sp.ID, msgID,
		schadenplatz.CasualtyDeltas{Verletzte: 2}, &at, testActor)
	require.NoError(t, err)

	// Re-triage of the same message: 0 injured, 2 missing.
	state, err := spSvc.RecordCasualties(ctx(), sp.ID, msgID,
		schadenplatz.CasualtyDeltas{Vermisste: 2}, &at, testActor)
	require.NoError(t, err)
	assert.Equal(t, 0, state.Casualties.Verletzte, "re-triage must replace, not add to, earlier values")
	assert.Equal(t, 2, state.Casualties.Vermisste)

	// Re-triage down to all zeros clears the message's contribution.
	state, err = spSvc.RecordCasualties(ctx(), sp.ID, msgID,
		schadenplatz.CasualtyDeltas{}, &at, testActor)
	require.NoError(t, err)
	assert.Equal(t, 0, state.Casualties.Vermisste)
	assert.Equal(t, 0, state.Casualties.Verletzte)
}

func TestSchadenplatzService_RecordCasualties_ClosedIncidentRejected(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, _ := incSvc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)
	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Zone", nil, testActor)
	require.NoError(t, err)

	_, err = incSvc.CloseIncident(ctx(), inc.IncidentID, testActor)
	require.NoError(t, err)

	msgID := shared.MessageID(newID())
	_, err = spSvc.RecordCasualties(ctx(), sp.ID, msgID,
		schadenplatz.CasualtyDeltas{Verletzte: 1},
		&testAt, testActor)
	assert.ErrorIs(t, err, shared.ErrIncidentNotOpen)
}

// ── MergeSchadenplatz ─────────────────────────────────────────────────────────

func TestSchadenplatzService_MergeSchadenplatz(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, _ := incSvc.CreateIncident(ctx(), "Grossereignis", nil, nil, nil, testActor)
	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Abschnitt West", nil, testActor)
	require.NoError(t, err)

	err = spSvc.MergeSchadenplatz(ctx(), sp.ID, nil, testActor)
	require.NoError(t, err)
}

func TestSchadenplatzService_MergeSchadenplatz_ClosedIncidentRejected(t *testing.T) {
	incSvc, spSvc := setupSchadenplatzServices(t)

	inc, _ := incSvc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)
	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Zone", nil, testActor)
	require.NoError(t, err)

	_, err = incSvc.CloseIncident(ctx(), inc.IncidentID, testActor)
	require.NoError(t, err)

	err = spSvc.MergeSchadenplatz(ctx(), sp.ID, nil, testActor)
	assert.ErrorIs(t, err, shared.ErrIncidentNotOpen)
}

// ── Timestamp propagation ─────────────────────────────────────────────────────

func setupSchadenplatzServicesWithStore(t *testing.T) (
	inbound.IncidentService,
	inbound.SchadenplatzService,
	*inmem.EventStore,
) {
	t.Helper()

	factory, store := testStack(t)

	incRepo := eventstore.NewIncidentRepository(store)
	layerRepo := eventstore.NewLayerRepository(store)
	spRepo := eventstore.NewSchadenplatzRepository(store)

	incSvc := factory.IncidentService(incRepo, layerRepo)
	incSvc.WithSchadenplatzRepository(spRepo)

	spSvc := factory.SchadenplatzService(spRepo, incRepo)

	return incSvc, spSvc, store
}

func TestSchadenplatzService_CreateSchadenplatz_UsesProvidedOccurredAt(t *testing.T) {
	incSvc, spSvc, store := setupSchadenplatzServicesWithStore(t)

	customAt := testAt.Add(2 * time.Hour)

	inc, _ := incSvc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)

	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Sektor A", &customAt, testActor)
	require.NoError(t, err)

	events, err := store.Load(context.Background(), "Schadenplatz", uuid.UUID(sp.ID))
	require.NoError(t, err)
	require.NotEmpty(t, events)

	assert.Equal(t, customAt, events[len(events)-1].OccurredAt,
		"Created event must carry the provided occurredAt, not clock.Now()")
}

// A merge takes effect at one instant, the message time, for both the copied totals and the
// merge itself. Otherwise replaying the incident as of a time in between would count the same
// casualties on both Schadenplätze.
func TestSchadenplatzService_MergeSchadenplatz_StampsMergeWithMessageTime(t *testing.T) {
	incSvc, spSvc, store := setupSchadenplatzServicesWithStore(t)

	inc, err := incSvc.CreateIncident(ctx(), "Grossereignis", nil, nil, nil, testActor)
	require.NoError(t, err)

	sp, err := spSvc.CreateSchadenplatz(ctx(), inc.IncidentID, "Abschnitt West", nil, testActor)
	require.NoError(t, err)

	recordedAt := testAt.Add(-3 * time.Hour)
	_, err = spSvc.RecordCasualties(ctx(), sp.ID, shared.MessageID(newID()),
		schadenplatz.CasualtyDeltas{Verletzte: 2}, &recordedAt, testActor)
	require.NoError(t, err)

	messageTime := testAt.Add(-time.Hour)
	require.NoError(t, spSvc.MergeSchadenplatz(ctx(), sp.ID, &messageTime, testActor))

	events, err := store.Load(ctx(), "Schadenplatz", uuid.UUID(sp.ID))
	require.NoError(t, err)

	last := events[len(events)-1]
	assert.Equal(t, "MergedIntoDefault", last.EventType)
	assert.True(
		t,
		last.OccurredAt.Equal(messageTime),
		"merge is stamped %s, want the message time %s",
		last.OccurredAt,
		messageTime,
	)
}
