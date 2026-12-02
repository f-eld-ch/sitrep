//go:build integration

package cli

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

func newPostgresTestStack(t *testing.T) *stack {
	t.Helper()

	dsn := pgtest.Pool(t).Config().ConnString()

	st, err := buildStack(t.Context(),
		withDSN(dsn),
		withImportConfig(importConfig{dir: t.TempDir(), maxSize: 64 << 20}),
	)
	require.NoError(t, err)
	t.Cleanup(st.Teardown)

	return st
}

// The bundle is the same whatever stores the events: JSON that Postgres rewrites and SQLite keeps
// verbatim must still hash alike, or the import would refuse its own export.
func TestStacks_ExportFromPostgresImportIntoSQLite(t *testing.T) {
	exportAndImport(t, newPostgresTestStack(t), newSQLiteTestStack(t))
}

func TestStacks_ExportFromSQLiteImportIntoPostgres(t *testing.T) {
	exportAndImport(t, newSQLiteTestStack(t), newPostgresTestStack(t))
}
