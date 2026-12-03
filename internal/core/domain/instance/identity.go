// Package instance implements the Identity aggregate: the history of the keys this server signs with.
//
// Only public facts are events. The private half of a key is a secret that must be destroyable, so it
// lives in its own table and never in the event log.
package instance

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// IdentityID is the fixed ID of the single stream that holds the identity of this server.
var IdentityID = uuid.MustParse("00000000-0000-0000-0000-000000000003")

// Identity is the aggregate root.
type Identity struct {
	root eventsourcing.Root

	keys   map[string]KeyCreated
	active string
}

// New creates an empty Identity ready to receive commands.
func New() *Identity {
	i := &Identity{keys: map[string]KeyCreated{}}
	i.root.SetID(IdentityID)
	eventsourcing.Register(i, KeyCreated{}, KeyRetired{})

	return i
}

// Root implements eventsourcing.Aggregate.
func (i *Identity) Root() *eventsourcing.Root { return &i.root }

// AggregateType implements eventsourcing.Aggregate.
func (i *Identity) AggregateType() string { return "InstanceIdentity" }

// Events

// KeyCreated records a new signing key. PublicKey is the unpadded URL-safe base64 of the raw key,
// KeyID its JWK thumbprint.
type KeyCreated struct {
	KeyID     string `json:"keyId"`
	Algorithm string `json:"algorithm"`
	PublicKey string `json:"publicKey"`
}

// KeyRetired records that a key is no longer used to sign. It stays listed so that what it signed
// can still be verified.
type KeyRetired struct {
	KeyID string `json:"keyId"`
}

// Queries

// ActiveKeyID returns the key that signs, or "" while the server has none.
func (i *Identity) ActiveKeyID() string { return i.active }

// Key returns a key by ID.
func (i *Identity) Key(keyID string) (KeyCreated, bool) {
	k, ok := i.keys[keyID]

	return k, ok
}

// Keys returns every key ever created, in no particular order.
func (i *Identity) Keys() []KeyCreated {
	out := make([]KeyCreated, 0, len(i.keys))
	for _, k := range i.keys {
		out = append(out, k)
	}

	return out
}

// Commands

// CreateKey records the new signing key. The server has one active key at a time; replacing it is
// a rotation, which retires the old one first.
func (i *Identity) CreateKey(keyID, algorithm, publicKey, actor string, at time.Time) error {
	if strings.TrimSpace(keyID) == "" || strings.TrimSpace(algorithm) == "" || strings.TrimSpace(publicKey) == "" {
		return fmt.Errorf("%w: a key needs an ID, an algorithm and a public key", shared.ErrInvalidInput)
	}

	if i.active != "" {
		return fmt.Errorf("%w: the server already has an active key", shared.ErrConflict)
	}

	if _, exists := i.keys[keyID]; exists {
		return fmt.Errorf("%w: key %s exists", shared.ErrConflict, keyID)
	}

	eventsourcing.TrackChange(i, KeyCreated{KeyID: keyID, Algorithm: algorithm, PublicKey: publicKey}, at, meta(actor))

	return nil
}

// RetireKey stops using a key to sign.
func (i *Identity) RetireKey(keyID, actor string, at time.Time) error {
	if _, exists := i.keys[keyID]; !exists {
		return shared.ErrNotFound
	}

	if i.active != keyID {
		return nil
	}

	eventsourcing.TrackChange(i, KeyRetired{KeyID: keyID}, at, meta(actor))

	return nil
}

// Transition implements eventsourcing.Aggregate. Total, I/O-free.
func (i *Identity) Transition(e eventsourcing.Event) error {
	switch d := e.Data.(type) {
	case KeyCreated:
		i.keys[d.KeyID] = d
		i.active = d.KeyID
	case KeyRetired:
		if i.active == d.KeyID {
			i.active = ""
		}
	default:
		return fmt.Errorf("instance.Transition: unhandled event type %T", e.Data)
	}

	return nil
}

func meta(actor string) map[string]any { return map[string]any{"actor": actor} }
