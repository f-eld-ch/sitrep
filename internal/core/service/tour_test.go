package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	inmemtour "github.com/f-eld-ch/sitrep/internal/adapter/outbound/tour/inmem"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/service"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

func newTourService() *service.TourService {
	return service.NewFactory(service.WithClock(fixedClock{t: testAt})).TourService(inmemtour.NewRepository())
}

func TestTourService_RecordTourCompletion_ReturnsCompletionAtClockTime(t *testing.T) {
	svc := newTourService()
	want := inbound.TourCompletion{TourID: "incident-list", Version: 1, CompletedAt: testAt}

	got, err := svc.RecordTourCompletion(ctx(), "incident-list", 1, testActor)
	require.NoError(t, err)
	assert.Equal(t, want, got)

	listed, err := svc.ListTourCompletions(ctx(), testActor)
	require.NoError(t, err)
	assert.Equal(t, []inbound.TourCompletion{want}, listed)
}

func TestTourService_ListTourCompletions_NoneIsEmpty(t *testing.T) {
	got, err := newTourService().ListTourCompletions(ctx(), testActor)
	require.NoError(t, err)
	assert.NotNil(t, got, "no completions is an empty list, not nil")
	assert.Empty(t, got)
}

func TestTourService_ListTourCompletions_OnlyTheActors(t *testing.T) {
	svc := newTourService()
	other := identity.Actor{Sub: "other-sub", Email: "other@example.com", Name: "Other"}

	_, err := svc.RecordTourCompletion(ctx(), "incident-list", 1, other)
	require.NoError(t, err)
	_, err = svc.RecordTourCompletion(ctx(), "incident-map", 2, testActor)
	require.NoError(t, err)

	got, err := svc.ListTourCompletions(ctx(), testActor)
	require.NoError(t, err)
	assert.Equal(t, []inbound.TourCompletion{
		{TourID: "incident-map", Version: 2, CompletedAt: testAt},
	}, got)
}

func TestTourService_RecordTourCompletion_InvalidInput(t *testing.T) {
	for name, tc := range map[string]struct {
		tourID  string
		version int
	}{
		"empty tour ID": {tourID: "", version: 1},
		"version 0":     {tourID: "incident-list", version: 0},
		"negative":      {tourID: "incident-list", version: -1},
	} {
		t.Run(name, func(t *testing.T) {
			svc := newTourService()

			_, err := svc.RecordTourCompletion(ctx(), tc.tourID, tc.version, testActor)
			require.ErrorIs(t, err, shared.ErrInvalidInput)

			got, err := svc.ListTourCompletions(ctx(), testActor)
			require.NoError(t, err)
			assert.Empty(t, got, "nothing is recorded")
		})
	}
}

func TestTourService_RecordTourCompletion_OlderVersionReturnsTheNewer(t *testing.T) {
	svc := newTourService()

	_, err := svc.RecordTourCompletion(ctx(), "incident-list", 2, testActor)
	require.NoError(t, err)

	got, err := svc.RecordTourCompletion(ctx(), "incident-list", 1, testActor)
	require.NoError(t, err)
	assert.Equal(t, 2, got.Version, "the recorded newer version is returned")

	listed, err := svc.ListTourCompletions(ctx(), testActor)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, 2, listed[0].Version)
}
