// Package eventcatalog lists every event-sourced aggregate and every event type of the
// domain in one place.
//
// The kernel keeps its type registry per aggregate instance, so code that works across
// aggregates (importing and exporting incidents, replication, the event schema tests)
// needs a catalog. It lives next to the domain packages because it has to import all of
// them; none of them imports it.
package eventcatalog

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/feature"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/instance"
	"github.com/f-eld-ch/sitrep/internal/core/domain/layer"
	"github.com/f-eld-ch/sitrep/internal/core/domain/message"
	"github.com/f-eld-ch/sitrep/internal/core/domain/resource"
	"github.com/f-eld-ch/sitrep/internal/core/domain/schadenplatz"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// Key identifies an event type. Names such as Imported or Renamed repeat across
// aggregates, so an event type is only unique together with its stream type.
type Key struct {
	StreamType string
	EventType  string
}

func (k Key) String() string { return k.StreamType + "/" + k.EventType }

// factories construct an empty aggregate for an ID. Add every new aggregate here.
var factories = []func(id uuid.UUID) eventsourcing.Aggregate{
	func(id uuid.UUID) eventsourcing.Aggregate { return incident.New(shared.IncidentID(id)) },
	func(id uuid.UUID) eventsourcing.Aggregate { return message.New(shared.MessageID(id)) },
	func(id uuid.UUID) eventsourcing.Aggregate { return layer.New(shared.LayerID(id)) },
	func(id uuid.UUID) eventsourcing.Aggregate { return feature.New(shared.FeatureID(id)) },
	func(id uuid.UUID) eventsourcing.Aggregate { return schadenplatz.New(shared.SchadenplatzID(id)) },
	func(id uuid.UUID) eventsourcing.Aggregate { return resource.New(shared.ResourceID(id)) },
	func(id uuid.UUID) eventsourcing.Aggregate { return access.NewIncidentAccess(shared.IncidentID(id)) },
	func(uuid.UUID) eventsourcing.Aggregate { return access.NewGlobalAccess() },
	func(id uuid.UUID) eventsourcing.Aggregate { return access.NewAccessGroup(id) },
	func(id uuid.UUID) eventsourcing.Aggregate { return transfer.NewByStreamID(id) },
	func(uuid.UUID) eventsourcing.Aggregate { return instance.New() },
}

// transferable lists the stream types that belong to an incident's content and may be
// exported, imported or replicated. Access streams are local decisions of a server and
// never travel.
var transferable = map[string]bool{
	"Incident":     true,
	"Message":      true,
	"Layer":        true,
	"Feature":      true,
	"Schadenplatz": true,
	"Resource":     true,
}

// StreamTypes returns the stream types of all aggregates, sorted.
func StreamTypes() []string {
	types := make([]string, 0, len(factories))

	for _, f := range factories {
		types = append(types, f(uuid.Nil).AggregateType())
	}

	slices.Sort(types)

	return types
}

// NewAggregate returns an empty aggregate of the given stream type, or false if the
// stream type is unknown.
func NewAggregate(streamType string, id uuid.UUID) (eventsourcing.Aggregate, bool) {
	for _, f := range factories {
		if a := f(id); a.AggregateType() == streamType {
			return a, true
		}
	}

	return nil, false
}

// eventTypes is built once: the aggregates and their registries are immutable, and Decode runs for
// every event of a bundle, so rebuilding the map each time would cost an allocation storm.
var eventTypes = sync.OnceValue(buildEventTypes)

// EventTypes returns the Go type of every event of every aggregate. The map is a copy, so the
// caller may change it.
func EventTypes() map[Key]reflect.Type { return maps.Clone(eventTypes()) }

func buildEventTypes() map[Key]reflect.Type {
	out := make(map[Key]reflect.Type)

	for _, f := range factories {
		a := f(uuid.Nil)

		for name, t := range eventsourcing.RegisteredTypes(a) {
			out[Key{StreamType: a.AggregateType(), EventType: name}] = t
		}
	}

	return out
}

// Keys returns all event type keys in a stable order.
func Keys() []Key {
	types := EventTypes()
	keys := make([]Key, 0, len(types))

	for k := range types {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, func(a, b Key) int {
		if a.StreamType != b.StreamType {
			return cmp.Compare(a.StreamType, b.StreamType)
		}

		return cmp.Compare(a.EventType, b.EventType)
	})

	return keys
}

// Transferable reports whether streams of this type may be exported, imported or
// replicated.
func Transferable(streamType string) bool { return transferable[streamType] }

// Decode decodes the JSON payload of an event into its registered Go type. With strict
// set, a member the type does not know is an error instead of being dropped, which is
// what a copy that rewrites events needs: silently losing fields written by a newer
// version would corrupt the copy.
func Decode(key Key, raw jsontext.Value, strict bool) (any, error) {
	t, ok := eventTypes()[key]
	if !ok {
		return nil, fmt.Errorf("eventcatalog: unknown event type %s", key)
	}

	ptr := reflect.New(t).Interface()

	var opts []json.Options
	if strict {
		opts = append(opts, json.RejectUnknownMembers(true))
	}

	if err := json.Unmarshal(raw, ptr, opts...); err != nil {
		return nil, fmt.Errorf("eventcatalog: decode %s: %w", key, err)
	}

	return reflect.ValueOf(ptr).Elem().Interface(), nil
}
