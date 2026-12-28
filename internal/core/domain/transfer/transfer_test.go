package transfer_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

func TestStreamIDIsStablePerIncident(t *testing.T) {
	t.Parallel()

	a, b := shared.IncidentID(uuid.New()), shared.IncidentID(uuid.New())

	first, second := transfer.StreamID(a), transfer.StreamID(a)
	assert.Equal(t, first, second)
	assert.NotEqual(t, transfer.StreamID(a), transfer.StreamID(b))
	assert.NotEqual(t, uuid.UUID(a), transfer.StreamID(a), "must not collide with the incident stream")
}

func TestRecordExportCountsAndAttributesOwner(t *testing.T) {
	t.Parallel()

	inc := shared.IncidentID(uuid.New())
	agg := transfer.New(inc)
	now := time.Now()

	require.NoError(t, agg.RecordExport(true, "alice", now))
	require.NoError(t, agg.RecordExport(false, "bob", now))

	assert.Equal(t, 2, agg.Exports())
	assert.Equal(t, uuid.UUID(inc), agg.OwnerIncidentID())
	require.Len(t, agg.Root().PendingEvents(), 2)
	assert.Equal(t, "alice", agg.Root().PendingEvents()[0].Metadata["actor"])
}

func TestRecordImportOnlyOnce(t *testing.T) {
	t.Parallel()

	inc := shared.IncidentID(uuid.New())
	agg := transfer.New(inc)
	from := transfer.ImportedFrom{
		SourceInstance:   "srv",
		SourceIncidentID: shared.IncidentID(uuid.New()),
		Mode:             transfer.ModeCopy,
		ShiftSeconds:     3600,
	}

	require.NoError(t, agg.RecordImport(from, "alice", time.Now()))
	require.ErrorIs(t, agg.RecordImport(from, "alice", time.Now()), shared.ErrConflict)

	require.NotNil(t, agg.Origin())
	assert.Equal(t, inc, agg.Origin().IncidentID)
	assert.Equal(t, transfer.ModeCopy, agg.Origin().Mode)
}

func TestReplayRestoresOwner(t *testing.T) {
	t.Parallel()

	inc := shared.IncidentID(uuid.New())
	src := transfer.New(inc)
	require.NoError(t, src.RecordExport(false, "alice", time.Now()))

	replayed := transfer.NewByStreamID(transfer.StreamID(inc))
	for _, e := range src.Root().PendingEvents() {
		require.NoError(t, eventsourcing.Apply(replayed, e))
	}

	assert.Equal(t, uuid.UUID(inc), replayed.OwnerIncidentID())
	assert.Equal(t, 1, replayed.Exports())
}

func TestImportStartedIsRecordedOnceAndBlocksAnotherImport(t *testing.T) {
	t.Parallel()

	inc := shared.IncidentID(uuid.New())
	agg := transfer.New(inc)
	started := transfer.ImportStarted{ImportID: "imp-1", SourceInstance: "srv", Mode: transfer.ModeCopy}

	require.NoError(t, agg.RecordImportStarted(started, "alice", time.Now()))
	assert.Equal(t, "imp-1", agg.ImportStarted())

	// A resumed run records the same import again: nothing changes.
	require.NoError(t, agg.RecordImportStarted(started, "alice", time.Now()))
	assert.Len(t, agg.Root().PendingEvents(), 1)

	started.ImportID = "imp-2"
	require.ErrorIs(t, agg.RecordImportStarted(started, "alice", time.Now()), shared.ErrConflict)
}

func TestImportCanBeDiscardedUntilItFinishes(t *testing.T) {
	t.Parallel()

	inc := shared.IncidentID(uuid.New())
	agg := transfer.New(inc)
	require.NoError(t, agg.RecordImportStarted(transfer.ImportStarted{ImportID: "imp-1"}, "alice", time.Now()))

	require.ErrorIs(
		t,
		agg.RecordImportDiscarded("other", "alice", time.Now()),
		shared.ErrNotFound,
		"only the import that started",
	)
	require.NoError(t, agg.RecordImportDiscarded("imp-1", "alice", time.Now()))
	assert.True(t, agg.Discarded())
	require.NoError(t, agg.RecordImportDiscarded("imp-1", "alice", time.Now()), "again changes nothing")

	finished := transfer.New(shared.IncidentID(uuid.New()))
	require.NoError(t, finished.RecordImportStarted(transfer.ImportStarted{ImportID: "imp-1"}, "alice", time.Now()))
	require.NoError(
		t,
		finished.RecordImport(
			transfer.ImportedFrom{SourceInstance: "srv", Mode: transfer.ModeCopy},
			"alice",
			time.Now(),
		),
	)
	require.ErrorIs(
		t,
		finished.RecordImportDiscarded("imp-1", "alice", time.Now()),
		shared.ErrConflict,
		"a finished import is not given up",
	)
	require.ErrorIs(
		t,
		finished.RecordImportStarted(transfer.ImportStarted{ImportID: "imp-2"}, "alice", time.Now()),
		shared.ErrConflict,
	)
}

func TestReplayRestoresAnUnfinishedImport(t *testing.T) {
	t.Parallel()

	inc := shared.IncidentID(uuid.New())
	src := transfer.New(inc)
	require.NoError(t, src.RecordImportStarted(transfer.ImportStarted{ImportID: "imp-1"}, "alice", time.Now()))
	require.NoError(t, src.RecordImportDiscarded("imp-1", "alice", time.Now()))

	replayed := transfer.NewByStreamID(transfer.StreamID(inc))
	for _, e := range src.Root().PendingEvents() {
		require.NoError(t, eventsourcing.Apply(replayed, e))
	}

	assert.Equal(t, "imp-1", replayed.ImportStarted())
	assert.True(t, replayed.Discarded())
	assert.Equal(t, uuid.UUID(inc), replayed.OwnerIncidentID())
}
