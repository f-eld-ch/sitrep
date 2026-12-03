package service_test

import (
	"crypto/ed25519"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem"
	keyrepo "github.com/f-eld-ch/sitrep/internal/adapter/outbound/instancekey/inmem"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/core/service"
	"github.com/f-eld-ch/sitrep/internal/platform/keys"
)

type keyStack struct {
	repo  *keyrepo.Repository
	store *inmem.EventStore
}

func newKeyStack() *keyStack {
	return &keyStack{repo: keyrepo.NewRepository(), store: inmem.NewEventStore()}
}

func (k *keyStack) service(t *testing.T, encryptionKey string) *service.InstanceKeyService {
	t.Helper()

	sealer, err := keys.NewSealer(encryptionKey)
	require.NoError(t, err)

	return service.NewInstanceKeyService(
		inmem.NewTransactor(), k.repo, eventstore.NewInstanceIdentityRepository(k.store), sealer, fixedClock{t: testAt},
	)
}

const testEncryptionKey = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

func TestInstanceKeyService_CreatesOneKeyAndKeepsIt(t *testing.T) {
	st := newKeyStack()
	svc := st.service(t, "")

	first, err := svc.EnsureKey(ctx())
	require.NoError(t, err)
	assert.NotEmpty(t, first.KeyID)
	assert.True(t, first.Active)
	assert.False(t, first.Encrypted, "without an encryption key the private key is stored in the clear")

	// Every start finds the same key.
	again, err := st.service(t, "").EnsureKey(ctx())
	require.NoError(t, err)
	assert.Equal(t, first.KeyID, again.KeyID)

	public, err := svc.PublicKeys(ctx())
	require.NoError(t, err)
	require.Len(t, public, 1)
	assert.Equal(t, first.KeyID, public[0].KeyID)
	assert.Equal(t, "Ed25519", public[0].Algorithm)
	assert.Equal(t, first.X, public[0].X)
}

func TestInstanceKeyService_SignaturesVerifyWithThePublishedKey(t *testing.T) {
	svc := newKeyStack().service(t, testEncryptionKey)

	info, err := svc.EnsureKey(ctx())
	require.NoError(t, err)
	assert.True(t, info.Encrypted)

	keyID, sig, err := svc.Sign(ctx(), []byte("bundle hash"))
	require.NoError(t, err)
	assert.Equal(t, info.KeyID, keyID)

	pub, err := keys.DecodePublic(info.X)
	require.NoError(t, err)
	assert.True(t, ed25519.Verify(pub, []byte("bundle hash"), sig))
	assert.Equal(t, keys.KeyID(pub), info.KeyID, "the key is named by its thumbprint")
}

func TestInstanceKeyService_ReplicasStartingTogetherEndUpWithOneKey(t *testing.T) {
	st := newKeyStack()

	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		ids = map[string]bool{}
	)

	for range 8 {
		wg.Go(func() {
			info, err := st.service(t, "").EnsureKey(ctx())
			if !assert.NoError(t, err) { //nolint:testifylint // require must not be called from a goroutine
				return
			}

			mu.Lock()
			ids[info.KeyID] = true
			mu.Unlock()
		})
	}

	wg.Wait()

	assert.Len(t, ids, 1, "every replica uses the same key")

	public, err := st.service(t, "").PublicKeys(ctx())
	require.NoError(t, err)
	assert.Len(t, public, 1, "and the history lists it once")
}

func TestInstanceKeyService_RecordsAKeyWhoseHistoryWasLost(t *testing.T) {
	st := newKeyStack()

	// A start that stopped after storing the key but before recording its public half.
	pub, priv, err := keys.Generate()
	require.NoError(t, err)
	sealer, err := keys.NewSealer("")
	require.NoError(t, err)
	sealed, err := sealer.Seal(priv.Seed())
	require.NoError(t, err)
	require.NoError(
		t,
		st.repo.Insert(ctx(), outbound.InstanceKey{KeyID: keys.KeyID(pub), PrivateKey: sealed, CreatedAt: testAt}),
	)

	public, err := st.service(t, "").PublicKeys(ctx())
	require.NoError(t, err)
	assert.Empty(t, public)

	info, err := st.service(t, "").EnsureKey(ctx())
	require.NoError(t, err)
	assert.Equal(t, keys.KeyID(pub), info.KeyID, "the existing key is kept, not replaced")

	public, err = st.service(t, "").PublicKeys(ctx())
	require.NoError(t, err)
	assert.Len(t, public, 1)
}

func TestInstanceKeyService_DoesNotReplaceAKeyItCannotOpen(t *testing.T) {
	st := newKeyStack()
	_, err := st.service(t, testEncryptionKey).EnsureKey(ctx())
	require.NoError(t, err)

	// The encryption key was removed or changed: refuse to start instead of making a new identity.
	_, err = st.service(t, "").EnsureKey(ctx())
	require.ErrorContains(t, err, "encrypted")

	_, err = st.service(t, "QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVowMTIzNDU=").EnsureKey(ctx())
	require.ErrorContains(t, err, "cannot be decrypted")

	// Turning encryption on later keeps a key that was stored in the clear, and encrypts it.
	plain := newKeyStack()
	first, err := plain.service(t, "").EnsureKey(ctx())
	require.NoError(t, err)
	later, err := plain.service(t, testEncryptionKey).EnsureKey(ctx())
	require.NoError(t, err)
	assert.Equal(t, first.KeyID, later.KeyID)

	stored, err := plain.repo.Active(ctx())
	require.NoError(t, err)
	sealer, err := keys.NewSealer(testEncryptionKey)
	require.NoError(t, err)
	assert.True(t, sealer.IsEncrypted(stored.PrivateKey), "the existing key is encrypted at rest now")

	_, err = plain.service(t, "").EnsureKey(ctx())
	require.ErrorContains(t, err, "encrypted", "and cannot be opened without the encryption key")
}

func TestInstanceKeyService_SigningNeedsAKey(t *testing.T) {
	_, _, err := newKeyStack().service(t, "").Sign(ctx(), []byte("x"))
	require.ErrorIs(t, err, shared.ErrNotFound)
}
