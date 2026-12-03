package keys_test

import (
	"crypto/ed25519"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/platform/keys"
)

// The example key and thumbprint of RFC 8037, appendix A.3.
func TestKeyID_MatchesTheRFCExample(t *testing.T) {
	t.Parallel()

	pub, err := keys.DecodePublic("11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo")
	require.NoError(t, err)

	assert.Equal(t, "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k", keys.KeyID(pub))
}

func TestGenerate_GivesAWorkingKeyWithAStableName(t *testing.T) {
	t.Parallel()

	pub, priv, err := keys.Generate()
	require.NoError(t, err)

	sig := ed25519.Sign(priv, []byte("hello"))
	assert.True(t, ed25519.Verify(pub, []byte("hello"), sig))
	assert.NotEmpty(t, keys.KeyID(pub))

	decoded, err := keys.DecodePublic(keys.EncodePublic(pub))
	require.NoError(t, err)
	assert.Equal(t, pub, decoded)
}

func TestDecodePublic_RejectsWrongInput(t *testing.T) {
	t.Parallel()

	_, err := keys.DecodePublic("not base64!")
	require.Error(t, err)

	_, err = keys.DecodePublic("AAAA")
	require.Error(t, err, "wrong length")
}

func TestSealer_RoundTripsWithAndWithoutEncryption(t *testing.T) {
	t.Parallel()

	secret := []byte("0123456789abcdef0123456789abcdef")

	plain, err := keys.NewSealer("")
	require.NoError(t, err)
	assert.False(t, plain.Encrypted())

	stored, err := plain.Seal(secret)
	require.NoError(t, err)

	got, err := plain.Open(stored)
	require.NoError(t, err)
	assert.Equal(t, secret, got)

	sealer, err := keys.NewSealer("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	require.NoError(t, err)
	assert.True(t, sealer.Encrypted())

	sealed, err := sealer.Seal(secret)
	require.NoError(t, err)
	assert.NotContains(t, string(sealed), string(secret), "the key is not stored in the clear")

	got, err = sealer.Open(sealed)
	require.NoError(t, err)
	assert.Equal(t, secret, got)

	// A key stored in the clear still opens once encryption is turned on.
	got, err = sealer.Open(stored)
	require.NoError(t, err)
	assert.Equal(t, secret, got)
}

func TestSealer_RefusesWhatItCannotOpen(t *testing.T) {
	t.Parallel()

	sealer, err := keys.NewSealer("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	require.NoError(t, err)

	sealed, err := sealer.Seal([]byte("secret"))
	require.NoError(t, err)

	noKey, err := keys.NewSealer("")
	require.NoError(t, err)
	_, err = noKey.Open(sealed)
	require.ErrorContains(t, err, "no encryption key")

	other, err := keys.NewSealer("QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVowMTIzNDU=")
	require.NoError(t, err)
	_, err = other.Open(sealed)
	require.ErrorContains(t, err, "cannot be decrypted")

	_, err = noKey.Open(nil)
	require.Error(t, err)
}

func TestNewSealer_ChecksTheKey(t *testing.T) {
	t.Parallel()

	_, err := keys.NewSealer("%%%")
	require.ErrorContains(t, err, "not base64")

	_, err = keys.NewSealer("QUJD")
	require.ErrorContains(t, err, "want 32")
}
