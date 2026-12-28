package outbound

import (
	"context"
	"time"

	"github.com/f-eld-ch/sitrep/internal/core/domain/instance"
)

// InstanceKey is the private half of a signing key, as stored. PrivateKey is sealed: whether it is
// encrypted depends on the configuration of the server that wrote it.
type InstanceKey struct {
	KeyID      string
	PrivateKey []byte
	CreatedAt  time.Time
	// RetiredAt is nil while the key is the one that signs.
	RetiredAt *time.Time
}

// InstanceKeyRepository stores the private signing keys of this server. It is a plain table, not
// events: a private key must be destroyable once rotated, and the event log is kept for years.
type InstanceKeyRepository interface {
	// Active returns the key that signs, or shared.ErrNotFound.
	Active(ctx context.Context) (InstanceKey, error)
	// Insert stores a new active key. It fails with shared.ErrConflict when an active key exists,
	// which is how replicas that start at once end up with one key.
	Insert(ctx context.Context, k InstanceKey) error
	// Reseal replaces the stored form of a key, for example once encryption is turned on.
	Reseal(ctx context.Context, keyID string, privateKey []byte) error
}

// KeySealer protects a private key for storage.
type KeySealer interface {
	Seal(plain []byte) ([]byte, error)
	Open(stored []byte) ([]byte, error)
	// Encrypted reports whether sealed keys are encrypted at rest.
	Encrypted() bool
	// IsEncrypted reports whether a stored key is encrypted.
	IsEncrypted(stored []byte) bool
}

// InstanceIdentityRepository loads and saves the public history of the server's keys.
type InstanceIdentityRepository interface {
	// Load returns shared.ErrNotFound until the first key was created.
	Load(ctx context.Context) (*instance.Identity, error)
	Save(ctx context.Context, a *instance.Identity) (Cursor, error)
}
