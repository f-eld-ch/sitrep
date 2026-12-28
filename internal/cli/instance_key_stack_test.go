package cli

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

const testSigningKeyEncryption = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

// startAndKey starts a stack on dsn, like the server does, and returns the key it signs with.
func startAndKey(t *testing.T, dsn, encryption string) (keyID string, encrypted bool) {
	t.Helper()

	st, err := buildStack(t.Context(), withDSN(dsn), withKeyEncryption(encryption))
	require.NoError(t, err)

	defer st.Teardown()

	info, err := st.InstanceKeySvc.EnsureKey(identity.WithActor(t.Context(), transferTestActor))
	require.NoError(t, err)

	return info.KeyID, info.Encrypted
}

// The key is created on the first start and is the same after a restart, with and without
// encryption, and starting with the wrong encryption key fails instead of making a new identity.
func TestSQLiteStack_KeepsItsSigningKeyAcrossRestarts(t *testing.T) {
	ctx := identity.WithActor(t.Context(), transferTestActor)
	dsn := filepath.Join(t.TempDir(), "sitrep.db")

	db, err := openGooseDB(ctx, dsn)
	require.NoError(t, err)

	provider, err := gooseProvider(db, dsn)
	require.NoError(t, err)

	_, err = provider.Up(ctx)
	require.NoError(t, err)
	require.NoError(t, db.Close())

	first, encrypted := startAndKey(t, dsn, "")
	assert.NotEmpty(t, first)
	assert.False(t, encrypted)

	second, _ := startAndKey(t, dsn, "")
	assert.Equal(t, first, second, "a restart keeps the identity")

	// Turning encryption on later keeps the key and encrypts it where it is stored.
	third, encrypted := startAndKey(t, dsn, testSigningKeyEncryption)
	assert.Equal(t, first, third)
	assert.True(t, encrypted)

	st, err := buildStack(t.Context(), withDSN(dsn), withKeyEncryption("QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVowMTIzNDU="))
	require.NoError(t, err)

	defer st.Teardown()

	// The key was encrypted when encryption was turned on, so another key cannot open it, and
	// the server refuses to start rather than make itself a new identity.
	_, err = st.InstanceKeySvc.EnsureKey(ctx)
	require.ErrorContains(t, err, "cannot be decrypted")
}

func TestBuildStack_RefusesABadEncryptionKey(t *testing.T) {
	_, err := buildStack(t.Context(), withKeyEncryption("too short"))
	require.ErrorContains(t, err, "signing key encryption")
}

func TestInmemStack_HasASigningKey(t *testing.T) {
	st, err := buildStack(t.Context())
	require.NoError(t, err)

	defer st.Teardown()

	info, err := st.InstanceKeySvc.EnsureKey(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, info.KeyID)
}
