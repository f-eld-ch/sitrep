package eventsourcing

import (
	"crypto/sha256"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

// OriginMetadataKey is the reserved metadata key that records where an event came from
// (an import or a replication) after it was copied from another stream or server. It
// is excluded from the canonical form so that adding or changing it never changes an
// event's hash.
const OriginMetadataKey = "origin"

// HashSize is the size of a canonical event hash in bytes.
const HashSize = sha256.Size

// Hash is the SHA-256 of an event's canonical form.
type Hash [HashSize]byte

// canonicalDocument is the exact set of fields that identify an event's content. The
// envelope timestamps are deliberately not part of it: PostgreSQL keeps microseconds,
// SQLite nanoseconds, so hashing them would change an event's hash after a round trip.
type canonicalDocument struct {
	StreamType string         `json:"streamType"`
	StreamID   string         `json:"streamId"`
	Version    int            `json:"version"`
	EventType  string         `json:"eventType"`
	Data       jsontext.Value `json:"data"`
	Metadata   jsontext.Value `json:"metadata"`
}

// CanonicalBytes returns the event's canonical form: RFC 8785 (JCS) JSON of the
// identity fields, the payload and the metadata without the reserved origin key.
//
// PostgreSQL stores payloads as jsonb, which reorders keys and normalises numbers, while
// SQLite keeps the text it was given. The canonical form removes that difference, so the
// same event has the same bytes on every backend and after any number of copies.
//
// JCS treats numbers as IEEE-754 doubles, so integers above 2^53 lose precision. No
// event field may hold such values (checked by the event schema tests).
func CanonicalBytes(e Event) ([]byte, error) {
	data, err := rawJSON(e.Data)
	if err != nil {
		return nil, fmt.Errorf("eventsourcing: canonical data of %s v%d: %w", e.EventType, e.Version, err)
	}

	metadata := make(map[string]any, len(e.Metadata))

	for k, v := range e.Metadata {
		if k == OriginMetadataKey {
			continue
		}

		metadata[k] = v
	}

	rawMetadata, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("eventsourcing: canonical metadata of %s v%d: %w", e.EventType, e.Version, err)
	}

	raw, err := json.Marshal(canonicalDocument{
		StreamType: e.StreamType,
		StreamID:   e.StreamID.String(),
		Version:    e.Version,
		EventType:  e.EventType,
		Data:       data,
		Metadata:   rawMetadata,
	})
	if err != nil {
		return nil, fmt.Errorf("eventsourcing: canonical form of %s v%d: %w", e.EventType, e.Version, err)
	}

	canonical := jsontext.Value(raw)
	if err := canonical.Canonicalize(); err != nil {
		return nil, fmt.Errorf("eventsourcing: canonicalize %s v%d: %w", e.EventType, e.Version, err)
	}

	return canonical, nil
}

// CanonicalHash returns the SHA-256 of the event's canonical form.
func CanonicalHash(e Event) (Hash, error) {
	canonical, err := CanonicalBytes(e)
	if err != nil {
		return Hash{}, err
	}

	return sha256.Sum256(canonical), nil
}

// ChainHash links an event's hash to the hash of the previous version in its stream, so
// that a stream's head hash vouches for every event before it.
func ChainHash(previous, current Hash) Hash {
	h := sha256.New()
	h.Write(previous[:])
	h.Write(current[:])

	var out Hash

	copy(out[:], h.Sum(nil))

	return out
}

// rawJSON returns data as JSON, whether it is still the raw persisted value or a decoded
// domain value.
func rawJSON(data any) (jsontext.Value, error) {
	if raw, ok := data.(jsontext.Value); ok {
		return raw, nil
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	return encoded, nil
}
