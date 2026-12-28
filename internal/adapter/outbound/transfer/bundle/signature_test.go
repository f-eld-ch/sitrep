package bundle_test

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/transfer/bundle"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

type testSigner struct {
	id   string
	priv ed25519.PrivateKey
}

func newSigner(t *testing.T, id string) (testSigner, ed25519.PublicKey) {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)

	return testSigner{id: id, priv: priv}, pub
}

func (s testSigner) KeyID() string                       { return s.id }
func (s testSigner) Sign(message []byte) ([]byte, error) { return ed25519.Sign(s.priv, message), nil }

func writeSigned(t *testing.T, signer outbound.BundleSigner, compress bool, blobs ...blobItem) []byte {
	t.Helper()

	var buf bytes.Buffer

	w, err := bundle.Codec{}.NewWriter(&buf, compress)
	require.NoError(t, err)

	if signer != nil {
		w.Sign(signer)
	}

	require.NoError(t, w.WriteHeader(header()))
	require.NoError(t, w.WriteEvents(sampleEvents()))

	for _, b := range blobs {
		meta := b.meta
		meta.SHA256 = sha256Hex(b.data)
		require.NoError(t, w.WriteBlob(meta, bytes.NewReader(b.data)))
	}

	require.NoError(t, w.Close())

	return buf.Bytes()
}

func TestSignedBundle_CarriesASignatureThatVerifies(t *testing.T) {
	t.Parallel()

	for _, compress := range []bool{false, true} {
		signer, pub := newSigner(t, "kid-1")
		data := writeSigned(t, signer, compress, blobOf("incidents/a/b", 3000))

		got, err := read(data, outbound.BundleLimits{})
		require.NoError(t, err)

		assert.True(t, got.header.Signed)
		assert.Equal(t, "kid-1", got.header.SigningKeyID)
		require.NotNil(t, got.trailer.Signature)
		assert.Equal(t, "kid-1", got.trailer.Signature.KeyID)
		assert.Equal(t, "Ed25519", got.trailer.Signature.Algorithm)
		assert.True(t, ed25519.Verify(pub, got.trailer.Signature.Message, got.trailer.Signature.Value),
			"the signature verifies over what the reader says was signed (compressed: %v)", compress)

		_, otherPub := newSigner(t, "kid-1")

		assert.False(t, ed25519.Verify(otherPub, got.trailer.Signature.Message, got.trailer.Signature.Value),
			"and only with the signer's key")
	}
}

func TestUnsignedBundle_HasNoSignature(t *testing.T) {
	t.Parallel()

	got, err := read(writeSigned(t, nil, false), outbound.BundleLimits{})
	require.NoError(t, err)

	assert.False(t, got.header.Signed)
	assert.Nil(t, got.trailer.Signature)
}

func TestSignedBundle_TheSignedMessageDependsOnEverythingBeforeTheTrailer(t *testing.T) {
	t.Parallel()

	signer, _ := newSigner(t, "kid-1")

	a, err := read(writeSigned(t, signer, false, blobOf("incidents/a/b", 100)), outbound.BundleLimits{})
	require.NoError(t, err)

	b, err := read(writeSigned(t, signer, false, blobOf("incidents/a/b", 101)), outbound.BundleLimits{})
	require.NoError(t, err)

	assert.NotEqual(
		t,
		a.trailer.Signature.Message,
		b.trailer.Signature.Message,
		"a different attachment is a different message",
	)
}

// frames splits an uncompressed bundle into its preamble and its length-delimited frames.
func frames(t *testing.T, data []byte) (preamble []byte, frames [][]byte) {
	t.Helper()

	preamble, rest := data[:8], data[8:]

	for len(rest) > 0 {
		size, n := binary.Uvarint(rest)
		require.Positive(t, n)

		end := n + int(size) //nolint:gosec // a test reading a bundle it just wrote
		frames = append(frames, rest[:end])
		rest = rest[end:]
	}

	return preamble, frames
}

func join(preamble []byte, parts ...[]byte) []byte {
	return append(bytes.Clone(preamble), bytes.Join(parts, nil)...)
}

func TestSignedBundle_AStrippedOrPlantedSignatureIsRefused(t *testing.T) {
	t.Parallel()

	signer, _ := newSigner(t, "kid-1")
	preamble, signed := frames(t, writeSigned(t, signer, false))
	_, unsigned := frames(t, writeSigned(t, nil, false))

	// The header still names a key, but the signature was cut off the end.
	last := len(unsigned) - 1
	stripped := join(preamble, append([][]byte{signed[0]}, unsigned[1:]...)...)
	_, err := read(stripped, outbound.BundleLimits{})
	require.ErrorIs(t, err, bundle.ErrInvalid)
	assert.Contains(t, err.Error(), "signature is missing")

	// An unsigned header with somebody else's signature on the end.
	planted := join(preamble, append(append([][]byte{unsigned[0]}, unsigned[1:last]...), signed[len(signed)-1])...)
	_, err = read(planted, outbound.BundleLimits{})
	require.ErrorIs(t, err, bundle.ErrInvalid)
	assert.Contains(t, err.Error(), "names no signing key")
}

func TestSignedBundle_ASignatureMadeWithAnotherKeyThanTheHeaderNamesIsRefused(t *testing.T) {
	t.Parallel()

	a, _ := newSigner(t, "kid-a")
	b, _ := newSigner(t, "kid-b")
	preamble, withA := frames(t, writeSigned(t, a, false))
	_, withB := frames(t, writeSigned(t, b, false))

	// Header of the one, trailer of the other.
	mixed := join(preamble, append(append([][]byte{}, withA[:len(withA)-1]...), withB[len(withB)-1])...)
	_, err := read(mixed, outbound.BundleLimits{})
	require.ErrorIs(t, err, bundle.ErrInvalid)
}

func TestSignedBundle_AnyChangeBreaksItBeforeTheSignatureIsLookedAt(t *testing.T) {
	t.Parallel()

	signer, pub := newSigner(t, "kid-1")
	data := writeSigned(t, signer, false)

	// Flip each byte in turn: the bundle must then either be refused as damaged or, in the rare
	// case that it still reads (a change inside a part nothing checks), not verify.
	for i := range data {
		damaged := bytes.Clone(data)
		damaged[i] ^= 0x01

		got, err := read(damaged, outbound.BundleLimits{})
		if err != nil {
			continue
		}

		if got.trailer.Signature == nil {
			continue // the signature itself was damaged away: refused above or unsigned
		}

		assert.False(t, ed25519.Verify(pub, got.trailer.Signature.Message, got.trailer.Signature.Value),
			"byte %d changed and the bundle still verifies", i)
	}
}
