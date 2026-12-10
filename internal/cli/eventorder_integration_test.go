//go:build integration

package cli

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres/projection"
	"github.com/f-eld-ch/sitrep/internal/testutil/pgtest"
)

// plantEventFromAnotherCluster writes an event with a transaction id this cluster has not issued,
// as a restore from a cluster with a higher counter leaves behind.
func plantEventFromAnotherCluster(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	_, err := pool.Exec(t.Context(), `
		INSERT INTO eventsourcing.events (stream_type, stream_id, version, event_type, data, metadata, occurred_at, xid)
		VALUES ('Incident', $1, 1, 'Opened', '{}', '{}', now(), '90000000000'::text::xid8)`, uuid.New())
	require.NoError(t, err)
}

func TestCheckEventOrder_Modes(t *testing.T) {
	pool := pgtest.Pool(t)

	plantEventFromAnotherCluster(t, pool)

	require.ErrorIs(t, checkEventOrder(t.Context(), pool, xidCheckFail), projection.ErrUnreadableEvents,
		"fail refuses to start")
	require.NoError(t, checkEventOrder(t.Context(), pool, xidCheckWarn), "warn logs and starts")
	require.NoError(t, checkEventOrder(t.Context(), pool, xidCheckOff), "off does not look")
}

func TestCheckEventOrder_HealthyDatabasePassesInEveryMode(t *testing.T) {
	pool := pgtest.Pool(t)

	for _, mode := range []xidCheckMode{xidCheckFail, xidCheckWarn, xidCheckOff} {
		require.NoError(t, checkEventOrder(t.Context(), pool, mode), string(mode))
	}
}
