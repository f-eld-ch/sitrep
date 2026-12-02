package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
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
func newSQLiteTestStack(t *testing.T, extra ...stackOption) *stack {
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

	opts := append([]stackOption{withDSN(dsn)}, extra...)
	st, err := buildStack(t.Context(), opts...)
	require.NoError(t, err)
	t.Cleanup(st.Teardown)

	// The server does this at startup; exports are signed with the key it creates.
	_, err = st.InstanceKeySvc.EnsureKey(ctx)
	require.NoError(t, err)

	return st
}

// testImportConfig is the import setting of a test stack, with the name it calls itself.
func testImportConfig(t *testing.T, instance string) stackOption {
	t.Helper()

	return withImportConfig(importConfig{dir: t.TempDir(), maxSize: 64 << 20, instance: instance})
}

// TestSQLiteStacks_ExportAnIncidentAndImportItElsewhere moves an incident between two real
// stacks, each with its own database: export on one, upload, preview and import on the other.
func TestSQLiteStacks_ExportAnIncidentAndImportItElsewhere(t *testing.T) {
	exportAndImport(
		t,
		newSQLiteTestStack(t, testImportConfig(t, "source.test")),
		newSQLiteTestStack(t, testImportConfig(t, "dest.test")),
	)
}

// exportAndImport exports an incident from source and imports it into dest, whatever database
// each stack runs on.
func exportAndImport(t *testing.T, source, dest *stack) inbound.ImportStatus {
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

	// "Done" means the read models have caught up: the incident is in the list and the importer may
	// use it right away, without waiting.
	list, err := dest.Queries.ListIncidents(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "Hochwasser", list[0].Name)

	ok, err := dest.IncidentAccessChecker.Can(ctx, actor.Sub, id, access.IncidentExport)
	require.NoError(t, err)
	assert.True(t, ok)

	return preview
}

// A signed export is verified by the importing server against the keys the exporting server
// publishes at /.well-known/jwks.json, which is fetched over HTTP like any other server's.
func TestSQLiteStacks_ASignedExportIsVerifiedWithTheKeyTheSourcePublishes(t *testing.T) {
	var source *stack

	published := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys, err := source.InstanceKeySvc.PublicKeys(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)

			return
		}

		set := []map[string]string{}
		for _, k := range keys {
			set = append(set, map[string]string{"kty": "OKP", "crv": k.Algorithm, "kid": k.KeyID, "x": k.X})
		}

		_ = json.NewEncoder(w).Encode(map[string]any{"keys": set})
	}))
	t.Cleanup(published.Close)

	// The source names itself by the address it publishes its keys at.
	name := strings.TrimPrefix(published.URL, "http://")
	source = newSQLiteTestStack(t, testImportConfig(t, name))
	dest := newSQLiteTestStack(t, testImportConfig(t, "dest.test"), withKeyDiscoveryAllowPrivate(true))

	preview := exportAndImport(t, source, dest)

	assert.True(t, preview.Preview.Signed)
	assert.Equal(t, "VERIFIED", preview.Preview.Signature)
	assert.Equal(t, name, preview.Preview.Signer)
}

func TestSQLiteStacks_ASignedExportFromAServerThatCannotBeAskedIsUnverifiable(t *testing.T) {
	source := newSQLiteTestStack(t, testImportConfig(t, "unreachable.invalid"))
	dest := newSQLiteTestStack(t, testImportConfig(t, "dest.test"))

	preview := exportAndImport(t, source, dest)

	assert.True(t, preview.Preview.Signed)
	assert.Equal(t, "UNVERIFIABLE", preview.Preview.Signature)
}
