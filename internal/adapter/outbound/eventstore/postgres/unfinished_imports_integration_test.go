//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/testutil/pgtest"
)

func startImport(
	t *testing.T, store *postgres.EventStore, tx *postgres.Transactor, importID string, finish, discard bool,
) shared.IncidentID {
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

	require.NoError(t, tx.WithinTx(t.Context(), func(ctx context.Context) error {
		_, err := store.Append(ctx, agg)

		return err
	}))

	return id
}

func TestIncidentRetention_UnfinishedImports(t *testing.T) {
	pool := pgtest.Pool(t)
	store, tx := postgres.NewEventStore(pool), postgres.NewTransactor(pool)
	retention := postgres.NewIncidentRetention(pool)

	unfinished := startImport(t, store, tx, "imp-unfinished", false, false)
	discarded := startImport(t, store, tx, "imp-discarded", false, true)
	_ = startImport(t, store, tx, "imp-finished", true, false)

	later, earlier := time.Now().UTC().Add(time.Hour), time.Now().UTC().Add(-time.Hour)

	got, err := retention.UnfinishedImports(t.Context(), later, 10)
	require.NoError(t, err)
	require.Len(t, got, 2, "older than the cutoff, or discarded; a finished import never")

	byIncident := map[shared.IncidentID]outbound.UnfinishedImport{}
	for _, u := range got {
		byIncident[u.IncidentID] = u
	}

	assert.Equal(t, "imp-unfinished", byIncident[unfinished].ImportID)
	assert.False(t, byIncident[unfinished].Discarded)
	assert.True(t, byIncident[discarded].Discarded)

	got, err = retention.UnfinishedImports(t.Context(), earlier, 10)
	require.NoError(t, err)
	require.Len(t, got, 1, "a recent import that is not discarded is left alone")
	assert.Equal(t, discarded, got[0].IncidentID)

	got, err = retention.UnfinishedImports(t.Context(), time.Time{}, 10)
	require.NoError(t, err)
	require.Len(t, got, 1, "no age cutoff returns only the discarded")

	got, err = retention.UnfinishedImports(t.Context(), later, 1)
	require.NoError(t, err)
	assert.Len(t, got, 1, "the limit is honoured")
}

func TestIncidentRetention_AnArchivedUnfinishedImportIsNoLongerFound(t *testing.T) {
	pool := pgtest.Pool(t)
	store, tx := postgres.NewEventStore(pool), postgres.NewTransactor(pool)
	retention := postgres.NewIncidentRetention(pool)

	id := startImport(t, store, tx, "imp-1", false, true)

	require.NoError(t, tx.WithinTx(t.Context(), func(ctx context.Context) error {
		return retention.Archive(ctx, id, time.Now().UTC())
	}))

	got, err := retention.UnfinishedImports(t.Context(), time.Now().UTC().Add(time.Hour), 10)
	require.NoError(t, err)
	assert.Empty(t, got)
}
