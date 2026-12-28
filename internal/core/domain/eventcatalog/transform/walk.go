// Package transform rewrites events when an incident is copied: Rekey gives every
// stream and entity new identifiers, and Retime moves every timestamp by the same
// amount. Both walk the decoded event structs by reflection, so a new identifier or time
// field is covered without touching this package (tests check every registered event).
package transform

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"reflect"
	"time"

	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

var timeType = reflect.TypeFor[time.Time]()

// isUUID reports whether t is a 16-byte array: uuid.UUID and every typed ID in the shared
// package are defined that way.
func isUUID(t reflect.Type) bool {
	return t.Kind() == reflect.Array && t.Len() == 16 && t.Elem().Kind() == reflect.Uint8
}

// visitor is called for every identifier and every time found in an event.
type visitor struct {
	uuid func(v reflect.Value) error // v is an addressable 16-byte array
	time func(v reflect.Value) error // v is an addressable time.Time
	// field is called for a struct member before it is walked. Returning true leaves the
	// member untouched.
	skip func(structType reflect.Type, field reflect.StructField) bool
	// str is called for every addressable string member.
	str func(structType reflect.Type, field reflect.StructField, v reflect.Value) error
}

// walk visits every value reachable from v. Free-form members (interface values such as
// GeoJSON maps) are left alone: they have no schema to follow.
func (vis *visitor) walk(v reflect.Value) error {
	t := v.Type()

	switch {
	case t == timeType:
		if vis.time == nil {
			return nil
		}

		return vis.time(v)
	case isUUID(t):
		if vis.uuid == nil {
			return nil
		}

		return vis.uuid(v)
	}

	switch t.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}

		return vis.walk(v.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}

			if vis.skip != nil && vis.skip(t, field) {
				continue
			}

			member := v.Field(i)

			if field.Type.Kind() == reflect.String && vis.str != nil {
				if err := vis.str(t, field, member); err != nil {
					return err
				}

				continue
			}

			if err := vis.walk(member); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if err := vis.walk(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			elem := reflect.New(t.Elem()).Elem()
			elem.Set(v.MapIndex(key))

			if err := vis.walk(elem); err != nil {
				return err
			}

			v.SetMapIndex(key, elem)
		}
	case reflect.Invalid, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128, reflect.Chan, reflect.Func,
		reflect.Interface, reflect.String, reflect.UnsafePointer:
		// Scalars hold no identifier or time, and interface values are free-form data.
	}

	return nil
}

// rewrite decodes the event's payload into its registered type (refusing members this
// version does not know, so nothing is silently dropped), lets the visitor change it, and
// returns the event with the re-encoded payload.
func rewrite(e eventsourcing.Event, vis *visitor) (eventsourcing.Event, error) {
	key := eventcatalog.Key{StreamType: e.StreamType, EventType: e.EventType}

	raw, ok := e.Data.(jsontext.Value)
	if !ok {
		encoded, err := json.Marshal(e.Data)
		if err != nil {
			return e, fmt.Errorf("transform: marshal %s: %w", key, err)
		}

		raw = encoded
	}

	typed, err := eventcatalog.Decode(key, raw, true)
	if err != nil {
		return e, fmt.Errorf("transform: %w", err)
	}

	value := reflect.New(reflect.TypeOf(typed)).Elem()
	value.Set(reflect.ValueOf(typed))

	if err := vis.walk(value); err != nil {
		return e, fmt.Errorf("transform: %s: %w", key, err)
	}

	data, err := json.Marshal(value.Interface())
	if err != nil {
		return e, fmt.Errorf("transform: marshal %s: %w", key, err)
	}

	e.Data = jsontext.Value(data)

	return e, nil
}
