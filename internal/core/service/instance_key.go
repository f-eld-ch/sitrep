package service

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/f-eld-ch/sitrep/internal/core/domain/instance"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/platform/keys"
)

// systemActor is recorded as the author of what the server does on its own.
const systemActor = "system"

// InstanceKeyService owns the signing key of this server: it creates it once, keeps the private half
// in a table and the public history as events, and signs with it.
type InstanceKeyService struct {
	tx       outbound.Transactor
	keys     outbound.InstanceKeyRepository
	identity outbound.InstanceIdentityRepository
	sealer   outbound.KeySealer
	clock    outbound.Clock
	tracer   trace.Tracer
}

// NewInstanceKeyService creates an InstanceKeyService.
func NewInstanceKeyService(
	tx outbound.Transactor,
	keyRepo outbound.InstanceKeyRepository,
	identity outbound.InstanceIdentityRepository,
	sealer outbound.KeySealer,
	clock outbound.Clock,
) *InstanceKeyService {
	return &InstanceKeyService{
		tx: tx, keys: keyRepo, identity: identity, sealer: sealer, clock: clock,
		tracer: otel.Tracer("github.com/f-eld-ch/sitrep/service"),
	}
}

// EnsureKey creates the signing key if the server has none. It is safe to call on every start and
// from several replicas at once: the key table allows one active key, so exactly one replica's key
// wins and the others use it. It also repairs a start that stopped between writing the key and
// recording its public half.
func (s *InstanceKeyService) EnsureKey(ctx context.Context) (inbound.InstanceKeyInfo, error) {
	ctx, span := s.tracer.Start(ctx, "InstanceKeyService.EnsureKey")
	defer span.End()

	info, err := s.ensureKey(ctx)
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)

		return inbound.InstanceKeyInfo{}, err
	}

	span.SetAttributes(attribute.String("key.id", info.KeyID))

	return info, nil
}

func (s *InstanceKeyService) ensureKey(ctx context.Context) (inbound.InstanceKeyInfo, error) {
	stored, err := s.keys.Active(ctx)
	if errors.Is(err, shared.ErrNotFound) {
		stored, err = s.create(ctx)
	}

	if err != nil {
		return inbound.InstanceKeyInfo{}, err
	}

	priv, err := s.open(stored)
	if err != nil {
		return inbound.InstanceKeyInfo{}, err
	}

	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok {
		return inbound.InstanceKeyInfo{}, errors.New("instance key: not an Ed25519 key")
	}

	if err := s.record(ctx, stored.KeyID, pub); err != nil {
		return inbound.InstanceKeyInfo{}, err
	}

	// A key stored in the clear before an encryption key was configured is encrypted now, so that
	// turning encryption on protects the key that already exists, not only future ones.
	if s.sealer.Encrypted() && !s.sealer.IsEncrypted(stored.PrivateKey) {
		sealed, err := s.sealer.Seal(priv.Seed())
		if err != nil {
			return inbound.InstanceKeyInfo{}, err
		}

		if err := s.keys.Reseal(ctx, stored.KeyID, sealed); err != nil {
			return inbound.InstanceKeyInfo{}, err
		}

		slog.InfoContext(ctx, "encrypted the signing key at rest", slog.String("key_id", stored.KeyID))
	}

	return s.keyInfo(stored, pub), nil
}

// create generates a key and stores it. If another replica stored its key first, that one is used.
func (s *InstanceKeyService) create(ctx context.Context) (outbound.InstanceKey, error) {
	pub, priv, err := keys.Generate()
	if err != nil {
		return outbound.InstanceKey{}, err
	}

	sealed, err := s.sealer.Seal(priv.Seed())
	if err != nil {
		return outbound.InstanceKey{}, err
	}

	k := outbound.InstanceKey{KeyID: keys.KeyID(pub), PrivateKey: sealed, CreatedAt: s.clock.Now()}

	err = s.keys.Insert(ctx, k)
	if errors.Is(err, shared.ErrConflict) {
		return s.keys.Active(ctx)
	}

	if err != nil {
		return outbound.InstanceKey{}, err
	}

	slog.InfoContext(ctx, "created the signing key of this server", slog.String("key_id", k.KeyID))

	return k, nil
}

func (s *InstanceKeyService) open(stored outbound.InstanceKey) (ed25519.PrivateKey, error) {
	seed, err := s.sealer.Open(stored.PrivateKey)
	if err != nil {
		return nil, err
	}

	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("instance key: stored key has %d bytes, want %d", len(seed), ed25519.SeedSize)
	}

	return ed25519.NewKeyFromSeed(seed), nil
}

// record makes sure the public history knows the active key.
func (s *InstanceKeyService) record(ctx context.Context, keyID string, pub ed25519.PublicKey) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		id, err := s.identity.Load(ctx)
		if errors.Is(err, shared.ErrNotFound) {
			id, err = instance.New(), nil
		}

		if err != nil {
			return err
		}

		if id.ActiveKeyID() == keyID {
			return nil
		}

		at := s.clock.Now()

		// The table and the history disagree about which key is active: the history is behind.
		if old := id.ActiveKeyID(); old != "" {
			if err := id.RetireKey(old, systemActor, at); err != nil {
				return err
			}
		}

		if err := id.CreateKey(keyID, keys.Algorithm, keys.EncodePublic(pub), systemActor, at); err != nil {
			return err
		}

		_, err = s.identity.Save(ctx, id)

		return err
	})
	// Another replica recorded the same key a moment earlier.
	if errors.Is(err, shared.ErrConflict) {
		return nil
	}

	return err
}

// PublicKeys implements inbound.InstanceKeyService.
func (s *InstanceKeyService) PublicKeys(ctx context.Context) ([]inbound.PublicKey, error) {
	id, err := s.identity.Load(ctx)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	out := make([]inbound.PublicKey, 0, len(id.Keys()))
	for _, k := range id.Keys() {
		out = append(out, inbound.PublicKey{
			KeyID: k.KeyID, Algorithm: k.Algorithm, X: k.PublicKey, Active: k.KeyID == id.ActiveKeyID(),
		})
	}

	// The active key first, the others by ID so the order is stable.
	slices.SortFunc(out, func(a, b inbound.PublicKey) int {
		switch {
		case a.Active != b.Active:
			if a.Active {
				return -1
			}

			return 1
		case a.KeyID < b.KeyID:
			return -1
		case a.KeyID > b.KeyID:
			return 1
		default:
			return 0
		}
	})

	return out, nil
}

// ActiveKey implements inbound.InstanceKeyService.
func (s *InstanceKeyService) ActiveKey(ctx context.Context) (inbound.InstanceKeyInfo, error) {
	stored, err := s.keys.Active(ctx)
	if err != nil {
		return inbound.InstanceKeyInfo{}, err
	}

	priv, err := s.open(stored)
	if err != nil {
		return inbound.InstanceKeyInfo{}, err
	}

	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok {
		return inbound.InstanceKeyInfo{}, errors.New("instance key: not an Ed25519 key")
	}

	return s.keyInfo(stored, pub), nil
}

// Sign implements inbound.InstanceKeyService.
func (s *InstanceKeyService) Sign(ctx context.Context, message []byte) (string, []byte, error) {
	stored, err := s.keys.Active(ctx)
	if err != nil {
		return "", nil, err
	}

	priv, err := s.open(stored)
	if err != nil {
		return "", nil, err
	}

	return stored.KeyID, ed25519.Sign(priv, message), nil
}

// keyInfo describes a stored key whose public half is pub.
func (s *InstanceKeyService) keyInfo(stored outbound.InstanceKey, pub ed25519.PublicKey) inbound.InstanceKeyInfo {
	return inbound.InstanceKeyInfo{
		KeyID:     stored.KeyID,
		Algorithm: keys.Algorithm,
		X:         keys.EncodePublic(pub),
		Active:    true,
		CreatedAt: stored.CreatedAt,
		Encrypted: s.sealer.Encrypted(),
	}
}
