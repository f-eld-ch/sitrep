package outbound

import (
	"context"
	"errors"
)

var (
	// ErrKeyNotFound means the server answered but does not publish the key.
	ErrKeyNotFound = errors.New("signing key not published by that server")
	// ErrKeyUnreachable means the server's keys could not be fetched: it cannot be reached, answered
	// something else, or is not a place this server is willing to ask.
	ErrKeyUnreachable = errors.New("could not fetch the signing keys of that server")
)

// KeyDirectory finds the public signing key of another SitRep server by asking it.
type KeyDirectory interface {
	// PublicKey returns the key with the given ID that the server named by instance (a domain,
	// with a port if it has one) publishes, as the unpadded URL-safe base64 of the raw Ed25519 key.
	PublicKey(ctx context.Context, instance, keyID string) (string, error)
}
