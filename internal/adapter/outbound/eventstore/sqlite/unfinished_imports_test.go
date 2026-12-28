package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sqlitestore "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/sqlite"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

// startImport records an import on a new incident and, as asked, finishes or discards it.
func (s *stack) startImport(t *testing.T, importID string, finish, discard bool) shared.IncidentID {
	t.Helper()

	id := shared.IncidentID(uuid.New())
	agg := transfer.New(id)
	now := time.Now().UTC()

	require.NoError(
		t,
		agg.RecordImportStarted(transfer.ImportStarted{ImportID: importID, Mode: transfer.ModeCopy}, "sys", now),
	)

	if discard {
		require.NoError(t, agg.RecordImportDiscarded(importID, "sys", now))
	}

	if finish {
		require.NoError(
			t,
			agg.RecordImport(transfer.ImportedFrom{SourceInstance: "srv", Mode: transfer.ModeCopy}, "sys", now),
		)
	}

	require.NoError(t, s.tx.WithinTx(t.Context(), func(ctx context.Context) error {
		_, err := s.store.Append(ctx, agg)

		return err
	}))

	return id
}

func TestIncidentRetention_UnfinishedImports(t *testing.T) {
	s := newStack(t)
	retention := sqlitestore.NewIncidentRetention(s.read)

	unfinished := s.startImport(t, "imp-unfinished", false, false)
	discarded := s.startImport(t, "imp-discarded", false, true)
	_ = s.startImport(t, "imp-finished", true, false)

	later := time.Now().UTC().Add(time.Hour)
	earlier := time.Now().UTC().Add(-time.Hour)

	byIncident := func(list []outbound.UnfinishedImport) map[shared.IncidentID]outbound.UnfinishedImport {
		out := map[shared.IncidentID]outbound.UnfinishedImport{}
		for _, u := range list {
			out[u.IncidentID] = u
		}

		return out
	}

	t.Run("older than the cutoff, or discarded; a finished import never", func(t *testing.T) {
		got, err := retention.UnfinishedImports(t.Context(), later, 10)
		require.NoError(t, err)
		require.Len(t, got, 2)

		m := byIncident(got)
		assert.Equal(t, "imp-unfinished", m[unfinished].ImportID)
		assert.False(t, m[unfinished].Discarded)
		assert.True(t, m[discarded].Discarded)
	})

	t.Run("a recent import that is not discarded is left alone", func(t *testing.T) {
		got, err := retention.UnfinishedImports(t.Context(), earlier, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, discarded, got[0].IncidentID)
	})

	t.Run("no age cutoff returns only the discarded", func(t *testing.T) {
		got, err := retention.UnfinishedImports(t.Context(), time.Time{}, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, discarded, got[0].IncidentID)
	})

	t.Run("the limit is honoured", func(t *testing.T) {
		got, err := retention.UnfinishedImports(t.Context(), later, 1)
		require.NoError(t, err)
		assert.Len(t, got, 1)
	})
}

func TestIncidentRetention_AnArchivedUnfinishedImportIsNoLongerFound(t *testing.T) {
	s := newStack(t)
	retention := sqlitestore.NewIncidentRetention(s.read)

	id := s.startImport(t, "imp-1", false, true)

	require.NoError(t, s.tx.WithinTx(t.Context(), func(ctx context.Context) error {
		return retention.Archive(ctx, id, time.Now().UTC())
	}))

	got, err := retention.UnfinishedImports(t.Context(), time.Now().UTC().Add(time.Hour), 10)
	require.NoError(t, err)
	assert.Empty(t, got, "the audit stream moved to the archive with the rest, so it is not offered again")
}
