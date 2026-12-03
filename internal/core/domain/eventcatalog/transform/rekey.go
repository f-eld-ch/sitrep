package transform

import (
	"fmt"
	"maps"
	"reflect"
	"strings"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// keptIdentifiers are members that point at something outside the incident, so copying
// the incident must not point them at a new, non-existent target.
var keptIdentifiers = map[eventcatalog.Key]map[string]bool{
	// The parent is another incident; the copy decides on its own what to do with the link.
	{StreamType: "Incident", EventType: "ParentLinked"}: {"ParentID": true},
}

// Rekeyer gives a copy of an incident new identifiers.
//
// The mapping is a pure function of the old and the new incident ID, so a retry after an
// interrupted import produces the same IDs and continues instead of duplicating.
type Rekeyer struct {
	oldIncident shared.IncidentID
	newIncident shared.IncidentID
}

// NewRekeyer returns a Rekeyer that moves the entities of oldIncident to newIncident.
func NewRekeyer(oldIncident, newIncident shared.IncidentID) *Rekeyer {
	return &Rekeyer{oldIncident: oldIncident, newIncident: newIncident}
}

// MapID returns the new identifier for an old one:
//   - the incident itself maps to the new incident ID,
//   - the message map division keeps its derivation from the incident ID, so a copy looks
//     like an incident that was opened with the new ID,
//   - everything else maps to a name-based UUID scoped to the new incident.
//
// The zero UUID stays zero.
func (r *Rekeyer) MapID(old uuid.UUID) uuid.UUID {
	switch old {
	case uuid.Nil:
		return uuid.Nil
	case uuid.UUID(r.oldIncident):
		return uuid.UUID(r.newIncident)
	case uuid.UUID(incident.MessageMapDivisionID(r.oldIncident)):
		return uuid.UUID(incident.MessageMapDivisionID(r.newIncident))
	default:
		return uuid.NewSHA1(uuid.UUID(r.newIncident), []byte(old.String()))
	}
}

// Event returns the event with its stream, every identifier in its payload, and any storage
// key rewritten. The envelope timestamps and the metadata are unchanged.
func (r *Rekeyer) Event(e eventsourcing.Event) (eventsourcing.Event, error) {
	key := eventcatalog.Key{StreamType: e.StreamType, EventType: e.EventType}
	kept := keptIdentifiers[key]

	out, err := rewrite(e, &visitor{
		uuid: func(v reflect.Value) error {
			var old uuid.UUID

			reflect.Copy(reflect.ValueOf(&old).Elem(), v)

			reflect.Copy(v, reflect.ValueOf(r.MapID(old)))

			return nil
		},
		skip: func(_ reflect.Type, field reflect.StructField) bool { return kept[field.Name] },
		str: func(_ reflect.Type, field reflect.StructField, v reflect.Value) error {
			if field.Name != "StorageKey" {
				return nil
			}

			mapped, err := r.MapStorageKey(v.String())
			if err != nil {
				return err
			}

			v.SetString(mapped)

			return nil
		},
	})
	if err != nil {
		return e, err
	}

	out.StreamID = r.MapID(e.StreamID)
	out.Metadata = maps.Clone(e.Metadata)

	return out, nil
}

// MapStorageKey rewrites incidents/<incidentID>/<attachmentID>. A key in another shape
// cannot be moved safely, so it is refused.
func (r *Rekeyer) MapStorageKey(key string) (string, error) {
	parts := strings.Split(key, "/")
	if len(parts) != 3 || parts[0] != "incidents" {
		return "", fmt.Errorf("unrecognised storage key %q", key)
	}

	incidentID, err := uuid.Parse(parts[1])
	if err != nil {
		return "", fmt.Errorf("unrecognised storage key %q: %w", key, err)
	}

	attachmentID, err := uuid.Parse(parts[2])
	if err != nil {
		return "", fmt.Errorf("unrecognised storage key %q: %w", key, err)
	}

	return "incidents/" + r.MapID(incidentID).String() + "/" + r.MapID(attachmentID).String(), nil
}
