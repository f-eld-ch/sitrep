package cli

import (
	"bytes"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

var transferTestActor = identity.Actor{Sub: "test-sub", Email: "test@example.com", Name: "Tester"}

// newSQLiteTestStack builds a stack on a fresh, migrated SQLite file.
func newSQLiteTestStack(t *testing.T) *stack {
	t.Helper()

	ctx := identity.WithActor(t.Context(), transferTestActor)
	dsn := filepath.Join(t.TempDir(), "sitrep.db")

	db, err := openGooseDB(ctx, dsn)
	require.NoError(t, err)

	provider, err := gooseProvider(db, dsn)
	require.NoError(t, err)

	_, err = provider.Up(ctx)
	require.NoError(t, err)
	require.NoError(t, db.Close())

	st, err := buildStack(t.Context(),
		withDSN(dsn),
		withImportConfig(importConfig{dir: t.TempDir(), maxSize: 64 << 20}),
	)
	require.NoError(t, err)
	t.Cleanup(st.Teardown)

	return st
}

// TestSQLiteStacks_ExportAnIncidentAndImportItElsewhere moves an incident between two real
// stacks, each with its own database: export on one, upload, preview and import on the other.
func TestSQLiteStacks_ExportAnIncidentAndImportItElsewhere(t *testing.T) {
	exportAndImport(t, newSQLiteTestStack(t), newSQLiteTestStack(t))
}

// exportAndImport exports an incident from source and imports it into dest, whatever database
// each stack runs on.
func exportAndImport(t *testing.T, source, dest *stack) {
	t.Helper()

	actor := transferTestActor
	ctx := identity.WithActor(t.Context(), actor)

	// Importing is for system administrators; the first user of a server becomes one.
	require.NoError(t, dest.AccessSvc.BootstrapFirstSystemAdmin(ctx, actor.Sub, actor))

	require.Eventually(t, func() bool {
		ok, err := dest.GlobalAccessChecker.Can(ctx, actor.Sub, access.SystemAdminManage)

		return err == nil && ok
	}, 10*time.Second, 50*time.Millisecond)

	created, err := source.IncidentSvc.CreateIncident(ctx, "Hochwasser", nil, nil, nil, actor)
	require.NoError(t, err)

	id := created.IncidentID

	// The access to the new incident is projected a moment after it is created.
	require.Eventually(t, func() bool {
		_, err := source.MessageSvc.RecordMessage(ctx, id,
			"Pegel steigt", "Beobachter", "", "Führung", "", shared.MediumRadio, nil, actor)

		return err == nil
	}, 10*time.Second, 50*time.Millisecond)

	var bundle bytes.Buffer

	require.Eventually(t, func() bool {
		bundle.Reset()

		_, err := source.TransferSvc.ExportIncident(ctx, id, inbound.ExportOptions{}, &bundle, actor)

		return err == nil
	}, 10*time.Second, 50*time.Millisecond, "the owner may export once their access is projected")

	// Upload in two chunks, preview, import.
	begun, err := dest.ImportSvc.BeginImport(ctx, actor)
	require.NoError(t, err)

	half := bundle.Len() / 2
	_, err = dest.ImportSvc.AppendImportChunk(ctx, begun.ID, 0, bytes.NewReader(bundle.Bytes()[:half]), actor)
	require.NoError(t, err)
	_, err = dest.ImportSvc.AppendImportChunk(ctx, begun.ID, int64(half), bytes.NewReader(bundle.Bytes()[half:]), actor)
	require.NoError(t, err)

	preview, err := dest.ImportSvc.PreviewImport(ctx, begun.ID, actor)
	require.NoError(t, err)
	assert.Equal(t, "Hochwasser", preview.Preview.IncidentName)
	assert.Equal(t, 1, preview.Preview.Messages)
	assert.False(t, preview.Preview.Exists)

	_, err = dest.ImportSvc.ConfirmImport(ctx, begun.ID, inbound.ImportOptions{Mode: inbound.ImportVerbatim}, actor)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		st, err := dest.ImportSvc.GetImportStatus(ctx, begun.ID, actor)

		return err == nil && st.State == "DONE"
	}, 15*time.Second, 50*time.Millisecond)

	// The projection builds the read model from the imported events, and the importer owns it.
	require.Eventually(t, func() bool {
		list, err := dest.Queries.ListIncidents(ctx)

		return err == nil && len(list) == 1 && list[0].Name == "Hochwasser"
	}, 15*time.Second, 50*time.Millisecond)

	require.Eventually(t, func() bool {
		ok, err := dest.IncidentAccessChecker.Can(ctx, actor.Sub, id, access.IncidentExport)

		return err == nil && ok
	}, 15*time.Second, 50*time.Millisecond)
}
