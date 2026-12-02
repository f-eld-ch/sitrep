//go:build integration

package cli

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/platform/identity"
	"github.com/f-eld-ch/sitrep/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

func newPostgresTestStack(t *testing.T, extra ...stackOption) *stack {
	t.Helper()

	dsn := pgtest.Pool(t).Config().ConnString()

	opts := append([]stackOption{withDSN(dsn), testImportConfig(t, "pg.test")}, extra...)
	st, err := buildStack(t.Context(), opts...)
	require.NoError(t, err)
	t.Cleanup(st.Teardown)

	_, err = st.InstanceKeySvc.EnsureKey(identity.WithActor(t.Context(), transferTestActor))
	require.NoError(t, err)

	return st
}

// The bundle is the same whatever stores the events: JSON that Postgres rewrites and SQLite keeps
// verbatim must still hash alike, or the import would refuse its own export.
func TestStacks_ExportFromPostgresImportIntoSQLite(t *testing.T) {
	exportAndImport(t, newPostgresTestStack(t), newSQLiteTestStack(t, testImportConfig(t, "dest.test")))
}

func TestStacks_ExportFromSQLiteImportIntoPostgres(t *testing.T) {
	exportAndImport(t, newSQLiteTestStack(t, testImportConfig(t, "source.test")), newPostgresTestStack(t))
}

// The key table and the identity history work on PostgreSQL too: one key, kept across restarts.
func TestPostgresStack_KeepsItsSigningKeyAcrossRestarts(t *testing.T) {
	dsn := pgtest.Pool(t).Config().ConnString()

	first, _ := startAndKey(t, dsn, "")
	second, _ := startAndKey(t, dsn, "")

	require.NotEmpty(t, first)
	require.Equal(t, first, second)
}
