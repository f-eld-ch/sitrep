package service

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"log/slog"

	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/platform/keys"
)

// BundleSigning is what a service needs of the signing key of this server to sign bundles.
type BundleSigning interface {
	ActiveKey(ctx context.Context) (inbound.InstanceKeyInfo, error)
	Sign(ctx context.Context, message []byte) (keyID string, signature []byte, err error)
}

// OwnKeys lists the public keys of this server.
type OwnKeys interface {
	PublicKeys(ctx context.Context) ([]inbound.PublicKey, error)
}

// bundleSigner adapts the key service to outbound.BundleSigner for the duration of one export.
type bundleSigner struct {
	ctx   context.Context //nolint:containedctx // the writer's Sign has no context; this is the export's
	keyID string
	key   BundleSigning
}

func (b *bundleSigner) KeyID() string { return b.keyID }

func (b *bundleSigner) Sign(message []byte) ([]byte, error) {
	id, sig, err := b.key.Sign(b.ctx, message)
	if err != nil {
		return nil, err
	}

	// The key was rotated while the bundle was written: the header names the old one.
	if id != b.keyID {
		return nil, errors.New("the signing key changed while the bundle was written")
	}

	return sig, nil
}

// SignatureStatus says what is known about who signed a bundle.
type SignatureStatus string

const (
	// SignatureNone: the bundle is not signed.
	SignatureNone SignatureStatus = "NONE"
	// SignatureVerified: signed, and the signature matches the key the signing server publishes (or
	// the key of this server itself).
	SignatureVerified SignatureStatus = "VERIFIED"
	// SignatureUnverifiable: signed, but the key could not be found, so the signature could not be
	// checked. The bundle may still be fine; its origin is not established.
	SignatureUnverifiable SignatureStatus = "UNVERIFIABLE"
	// SignatureInvalid: signed, and the signature does not match the content or the key.
	SignatureInvalid SignatureStatus = "INVALID"
)

// SignatureCheck is the outcome of checking the signature of a bundle.
type SignatureCheck struct {
	Status SignatureStatus
	// Signer is the server that wrote the bundle, as named in its header (a claim, until verified).
	Signer string
	KeyID  string
	// Reason says why a signature could not be verified or did not verify.
	Reason string
}

// checkSignature verifies the signature of a bundle against the key of the server that wrote it: a
// server that signed itself needs no network, any other server is asked for its published keys.
func (s *ImportService) checkSignature(
	ctx context.Context, h outbound.BundleHeader, t outbound.BundleTrailer,
) SignatureCheck {
	if !h.Signed || t.Signature == nil {
		return SignatureCheck{Status: SignatureNone}
	}

	check := SignatureCheck{Signer: h.SourceInstanceID, KeyID: t.Signature.KeyID}

	x, err := s.signerKey(ctx, h.SourceInstanceID, t.Signature.KeyID)
	if err != nil {
		check.Status = SignatureUnverifiable
		check.Reason = err.Error()

		slog.InfoContext(ctx, "bundle signature could not be verified",
			slog.String("signer", h.SourceInstanceID), slog.String("key_id", t.Signature.KeyID),
			slog.String("reason", err.Error()))

		return check
	}

	pub, err := keys.DecodePublic(x)
	if err != nil || keys.KeyID(pub) != t.Signature.KeyID {
		// A server that names a key by an ID that is not that key's thumbprint is not to be believed.
		check.Status = SignatureInvalid
		check.Reason = "the published key does not match its ID"

		return check
	}

	if !ed25519.Verify(pub, t.Signature.Message, t.Signature.Value) {
		check.Status = SignatureInvalid
		check.Reason = "the signature does not match the content of the bundle"

		return check
	}

	check.Status = SignatureVerified

	return check
}

// signerKey returns the public key of the signer: from this server's own keys when it wrote the
// bundle itself, from the signer's published keys otherwise.
func (s *ImportService) signerKey(ctx context.Context, signer, keyID string) (string, error) {
	if signer != "" && signer == s.instanceID {
		if s.ownKeys == nil {
			return "", errors.New("this server cannot check its own signatures")
		}

		own, err := s.ownKeys.PublicKeys(ctx)
		if err != nil {
			return "", err
		}

		for _, k := range own {
			if k.KeyID == keyID {
				return k.X, nil
			}
		}

		return "", fmt.Errorf("this server has no key %s, although the bundle says it comes from it", keyID)
	}

	if s.directory == nil {
		return "", errors.New("this server does not look up the keys of other servers")
	}

	x, err := s.directory.PublicKey(ctx, signer, keyID)
	if err != nil {
		return "", err
	}

	return x, nil
}
