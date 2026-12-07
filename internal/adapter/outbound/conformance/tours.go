package conformance

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

// RunTourCompletions runs the tour completion repository sub-suite.
func RunTourCompletions(t *testing.T, f Factory) {
	t.Helper()

	b := f(t)
	if b.Tours == nil {
		t.Skip("backend does not provide TourCompletionRepository")
	}

	// withUser returns a fresh backend with the user sub|001, as completions refer to a user.
	// A backend without users accepts completions for any sub.
	withUser := func(t *testing.T) *Backend {
		t.Helper()

		b := f(t)
		if b.Users != nil {
			require.NoError(t, b.Users.Upsert(t.Context(), "sub|001", "user1@example.com", "User 1"))
		}

		return b
	}

	first := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	later := first.Add(time.Hour)

	// assertCompletions compares by instant: backends may return another time zone.
	assertCompletions := func(t *testing.T, want, got []outbound.TourCompletion) {
		t.Helper()

		require.Len(t, got, len(want))

		for i := range want {
			assert.Equal(t, want[i].TourID, got[i].TourID)
			assert.Equal(t, want[i].Version, got[i].Version)
			assert.True(t, want[i].CompletedAt.Equal(got[i].CompletedAt),
				"completed at %s, want %s", got[i].CompletedAt, want[i].CompletedAt)
		}
	}

	t.Run("NoCompletions_EmptyList", func(t *testing.T) {
		b := withUser(t)

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|001")
		require.NoError(t, err)
		assert.NotNil(t, got, "no completions is an empty list, not nil")
		assert.Empty(t, got)
	})

	t.Run("SaveTourCompletion_Listed", func(t *testing.T) {
		b := withUser(t)

		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 1, first))

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|001")
		require.NoError(t, err)
		assertCompletions(t, []outbound.TourCompletion{
			{TourID: "incident-list", Version: 1, CompletedAt: first},
		}, got)
	})

	t.Run("CompletionsArePerUser", func(t *testing.T) {
		b := withUser(t)

		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 1, first))

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|002")
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("OrderedByTourID", func(t *testing.T) {
		b := withUser(t)

		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-map", 1, first))
		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-dashboard", 2, later))

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|001")
		require.NoError(t, err)
		assertCompletions(t, []outbound.TourCompletion{
			{TourID: "incident-dashboard", Version: 2, CompletedAt: later},
			{TourID: "incident-map", Version: 1, CompletedAt: first},
		}, got)
	})

	t.Run("NewerVersion_Replaces", func(t *testing.T) {
		b := withUser(t)

		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 1, first))
		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 2, later))

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|001")
		require.NoError(t, err)
		assertCompletions(t, []outbound.TourCompletion{
			{TourID: "incident-list", Version: 2, CompletedAt: later},
		}, got)
	})

	t.Run("OlderVersion_ChangesNothing", func(t *testing.T) {
		b := withUser(t)

		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 2, first))
		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 1, later))

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|001")
		require.NoError(t, err)
		assertCompletions(t, []outbound.TourCompletion{
			{TourID: "incident-list", Version: 2, CompletedAt: first},
		}, got)
	})

	t.Run("SameVersionAgain_KeepsFirstTime", func(t *testing.T) {
		b := withUser(t)

		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 1, first))
		require.NoError(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 1, later))

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|001")
		require.NoError(t, err)
		assertCompletions(t, []outbound.TourCompletion{
			{TourID: "incident-list", Version: 1, CompletedAt: first},
		}, got)
	})

	t.Run("InvalidInput_Rejected", func(t *testing.T) {
		b := withUser(t)

		require.Error(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "", 1, first), "empty tour ID")
		require.Error(t, b.Tours.SaveTourCompletion(t.Context(), "sub|001", "incident-list", 0, first), "version 0")

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|001")
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("UnknownUser_Rejected", func(t *testing.T) {
		b := f(t)
		if b.Users == nil {
			t.Skip("backend has no users to check against")
		}

		require.Error(t, b.Tours.SaveTourCompletion(t.Context(), "sub|unknown", "incident-list", 1, first))

		got, err := b.Tours.ListTourCompletions(t.Context(), "sub|unknown")
		require.NoError(t, err)
		assert.Empty(t, got)
	})
}
