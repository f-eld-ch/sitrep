// Package keys holds the cryptography of the server's own identity: generating its signing key,
// naming it, and sealing the private half for storage.
//
// Allowed imports: stdlib only.
package keys

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

// Algorithm is the signature algorithm of the server's key.
const Algorithm = "Ed25519"

// Generate creates a new Ed25519 key pair.
func Generate() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("keys: generate: %w", err)
	}

	return pub, priv, nil
}

// EncodePublic returns the public key in the unpadded URL-safe base64 form used in JWKs.
func EncodePublic(pub ed25519.PublicKey) string { return base64.RawURLEncoding.EncodeToString(pub) }

// DecodePublic is the inverse of EncodePublic.
func DecodePublic(s string) (ed25519.PublicKey, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("keys: decode public key: %w", err)
	}

	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("keys: public key has %d bytes, want %d", len(raw), ed25519.PublicKeySize)
	}

	return raw, nil
}

// KeyID names a key by its JWK thumbprint (RFC 7638, SHA-256, unpadded URL-safe base64). The
// thumbprint of a key is the same on every server, so it doubles as the fingerprint people compare.
func KeyID(pub ed25519.PublicKey) string {
	// The members in lexicographic order, without whitespace, as the RFC requires.
	jwk := `{"crv":"Ed25519","kty":"OKP","x":"` + EncodePublic(pub) + `"}`
	sum := sha256.Sum256([]byte(jwk))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// Sealer protects the private key at rest. With a key it encrypts with AES-256-GCM; without one it
// stores the key as it is, which the caller should tell the administrator about.
type Sealer struct{ aead cipher.AEAD }

const (
	markerPlain  byte = 0
	markerSealed byte = 1
)

// NewSealer returns a Sealer. encryptionKey is 32 bytes encoded as base64 (standard or URL-safe,
// padded or not); empty means no encryption.
func NewSealer(encryptionKey string) (*Sealer, error) {
	if encryptionKey == "" {
		return &Sealer{}, nil
	}

	raw, err := decodeBase64(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("keys: the encryption key is not base64: %w", err)
	}

	if len(raw) != 32 {
		return nil, fmt.Errorf("keys: the encryption key has %d bytes, want 32 (openssl rand -base64 32)", len(raw))
	}

	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, fmt.Errorf("keys: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("keys: %w", err)
	}

	return &Sealer{aead: aead}, nil
}

func decodeBase64(s string) ([]byte, error) {
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding,
	} {
		if raw, err := enc.DecodeString(s); err == nil {
			return raw, nil
		}
	}

	return nil, errors.New("invalid base64")
}

// IsEncrypted reports whether a stored key is encrypted, as opposed to stored in the clear.
func (s *Sealer) IsEncrypted(stored []byte) bool { return len(stored) > 0 && stored[0] == markerSealed }

// Encrypted reports whether sealed keys are encrypted.
func (s *Sealer) Encrypted() bool { return s.aead != nil }

// Seal prepares a private key for storage.
func (s *Sealer) Seal(plain []byte) ([]byte, error) {
	if s.aead == nil {
		return append([]byte{markerPlain}, plain...), nil
	}

	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("keys: nonce: %w", err)
	}

	out := append([]byte{markerSealed}, nonce...)

	return s.aead.Seal(out, nonce, plain, nil), nil
}

// Open returns the private key from its stored form. A key that was stored encrypted cannot be
// opened without the encryption key, and a key stored in the clear opens either way.
func (s *Sealer) Open(stored []byte) ([]byte, error) {
	if len(stored) == 0 {
		return nil, errors.New("keys: empty stored key")
	}

	switch stored[0] {
	case markerPlain:
		return stored[1:], nil
	case markerSealed:
		if s.aead == nil {
			return nil, errors.New("keys: the signing key is encrypted but no encryption key is configured")
		}

		n := s.aead.NonceSize()
		if len(stored) < 1+n {
			return nil, errors.New("keys: stored key is too short")
		}

		plain, err := s.aead.Open(nil, stored[1:1+n], stored[1+n:], nil)
		if err != nil {
			return nil, errors.New(
				"keys: the signing key cannot be decrypted; is the encryption key the one it was stored with?",
			)
		}

		return plain, nil
	default:
		return nil, fmt.Errorf("keys: unknown stored key format %d", stored[0])
	}
}
