// Package inmem keeps the private signing keys of this server in memory, for tests and for running
// without a database. The keys are lost on restart.
package inmem

import (
	"context"
	"sync"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

var _ outbound.InstanceKeyRepository = (*Repository)(nil)

// Repository implements outbound.InstanceKeyRepository.
type Repository struct {
	mu   sync.Mutex
	keys []outbound.InstanceKey
}

func NewRepository() *Repository { return &Repository{} }

// Active implements outbound.InstanceKeyRepository.
func (r *Repository) Active(context.Context) (outbound.InstanceKey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, k := range r.keys {
		if k.RetiredAt == nil {
			return k, nil
		}
	}

	return outbound.InstanceKey{}, shared.ErrNotFound
}

// Insert implements outbound.InstanceKeyRepository.
func (r *Repository) Insert(_ context.Context, k outbound.InstanceKey) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.keys {
		if existing.KeyID == k.KeyID || (existing.RetiredAt == nil && k.RetiredAt == nil) {
			return shared.ErrConflict
		}
	}

	r.keys = append(r.keys, k)

	return nil
}

// Reseal implements outbound.InstanceKeyRepository.
func (r *Repository) Reseal(_ context.Context, keyID string, privateKey []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.keys {
		if r.keys[i].KeyID == keyID {
			r.keys[i].PrivateKey = privateKey

			return nil
		}
	}

	return shared.ErrNotFound
}
