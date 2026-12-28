package instance_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/instance"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

var at = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

func TestCreateKeyMakesItActive(t *testing.T) {
	t.Parallel()

	id := instance.New()
	require.NoError(t, id.CreateKey("kid-1", "Ed25519", "cHVi", "system", at))

	assert.Equal(t, "kid-1", id.ActiveKeyID())
	key, ok := id.Key("kid-1")
	require.True(t, ok)
	assert.Equal(t, "cHVi", key.PublicKey)
	assert.Equal(t, "InstanceIdentity", id.AggregateType())
	assert.Equal(t, instance.IdentityID, id.Root().ID())
}

func TestCreateKeyRefusesInvalidInputAndASecondActiveKey(t *testing.T) {
	t.Parallel()

	id := instance.New()
	require.ErrorIs(t, id.CreateKey("", "Ed25519", "cHVi", "system", at), shared.ErrInvalidInput)
	require.ErrorIs(t, id.CreateKey("k", " ", "cHVi", "system", at), shared.ErrInvalidInput)
	require.ErrorIs(t, id.CreateKey("k", "Ed25519", "", "system", at), shared.ErrInvalidInput)

	require.NoError(t, id.CreateKey("kid-1", "Ed25519", "cHVi", "system", at))
	require.ErrorIs(t, id.CreateKey("kid-2", "Ed25519", "cHVi", "system", at), shared.ErrConflict)
}

func TestRetireKeyKeepsItListedForVerification(t *testing.T) {
	t.Parallel()

	id := instance.New()
	require.NoError(t, id.CreateKey("kid-1", "Ed25519", "cHVi", "system", at))
	require.NoError(t, id.RetireKey("kid-1", "system", at))

	assert.Empty(t, id.ActiveKeyID())
	assert.Len(t, id.Keys(), 1)
	require.ErrorIs(t, id.RetireKey("nope", "system", at), shared.ErrNotFound)

	// A new key may follow once the old one is retired.
	require.NoError(t, id.CreateKey("kid-2", "Ed25519", "cHVi", "system", at))
	assert.Equal(t, "kid-2", id.ActiveKeyID())
	assert.Len(t, id.Keys(), 2)
}

func TestReplayRestoresTheState(t *testing.T) {
	t.Parallel()

	src := instance.New()
	require.NoError(t, src.CreateKey("kid-1", "Ed25519", "cHVi", "system", at))

	replayed := instance.New()
	for _, e := range src.Root().PendingEvents() {
		require.NoError(t, eventsourcing.Apply(replayed, e))
	}

	assert.Equal(t, "kid-1", replayed.ActiveKeyID())
}
