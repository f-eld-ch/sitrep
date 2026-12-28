//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres"
	"github.com/f-eld-ch/sitrep/internal/testutil/pgtest"
)

// CheckHeld compares the key with pg_locks.objid, an unsigned OID. About half of all lock names hash to
// a key with the high bit set (a negative int32), which used to fail to encode. TestLockKey_NegativeKeys
// (lock_test.go) pins that these names really are negative, except "postgres-projector", the positive case.
func TestProjectorLock_CheckHeldWithNegativeKeys(t *testing.T) {
	for _, name := range []string{"postgres-projector", "tiles", "a", "b", "c", "d", "e", "f"} {
		t.Run(name, func(t *testing.T) {
			lock := postgres.NewProjectorLock(pgtest.Pool(t))

			release, err := lock.Acquire(t.Context(), name)
			require.NoError(t, err)

			// Also when an assertion fails: the pool cannot close while the lock holds a connection.
			t.Cleanup(release)

			require.NoError(t, lock.CheckHeld(t.Context()), "the lock is held")

			release()

			require.Error(t, lock.CheckHeld(t.Context()), "the lock is released")
		})
	}
}
