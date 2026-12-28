// Package catalogtest holds test helpers over the event catalog: a deterministic filler
// that builds a fully populated value of any event type, and a schema description used
// to freeze the persisted shape of events.
//
// It is only imported from tests.
package catalogtest

import (
	"fmt"
	"hash/fnv"
	"reflect"
	"time"

	"github.com/google/uuid"
)

var (
	timeType = reflect.TypeFor[time.Time]()
	baseTime = time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	idSpace  = uuid.MustParse("5c0c8b66-0f4f-4f6e-9a1f-3a8f5a1c9d11")
)

// Fill returns a deterministic, fully populated value of type t: every field is set,
// slices and maps hold one element, pointers are non-nil, identifiers are distinct UUIDs
// derived from the field path and times are distinct instants derived from the field
// path. The same type always yields the same value, so the result can be frozen in test
// data.
func Fill(t reflect.Type) reflect.Value { return fill(t, "") }

func fill(t reflect.Type, path string) reflect.Value {
	switch {
	case t == timeType:
		return reflect.ValueOf(baseTime.Add(time.Duration(pathHash(path)%100000) * time.Minute))
	case t.Kind() == reflect.Array && t.Len() == 16 && t.Elem().Kind() == reflect.Uint8:
		id := uuid.NewSHA1(idSpace, []byte(path))
		v := reflect.New(t).Elem()
		reflect.Copy(v, reflect.ValueOf(id))

		return v
	}

	switch t.Kind() {
	case reflect.Pointer:
		v := reflect.New(t.Elem())
		v.Elem().Set(fill(t.Elem(), path))

		return v
	case reflect.Struct:
		v := reflect.New(t).Elem()

		for i := range t.NumField() {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}

			v.Field(i).Set(fill(field.Type, path+"."+field.Name))
		}

		return v
	case reflect.Array:
		v := reflect.New(t).Elem()

		for i := range t.Len() {
			v.Index(i).Set(fill(t.Elem(), fmt.Sprintf("%s[%d]", path, i)))
		}

		return v
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return reflect.ValueOf([]byte("data")).Convert(t)
		}

		v := reflect.MakeSlice(t, 1, 1)
		v.Index(0).Set(fill(t.Elem(), path+"[0]"))

		return v
	case reflect.Map:
		v := reflect.MakeMap(t)
		v.SetMapIndex(reflect.ValueOf("k").Convert(t.Key()), fill(t.Elem(), path+".k"))

		return v
	case reflect.Interface:
		v := reflect.New(t).Elem()
		v.Set(reflect.ValueOf("v"))

		return v
	case reflect.String:
		return reflect.ValueOf("s").Convert(t)
	case reflect.Bool:
		return reflect.ValueOf(true).Convert(t)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return reflect.ValueOf(int64(1 + pathHash(path)%100)).Convert(t)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return reflect.ValueOf(1 + pathHash(path)%100).Convert(t)
	case reflect.Float32, reflect.Float64:
		return reflect.ValueOf(1.5).Convert(t)
	case reflect.Invalid, reflect.Uintptr, reflect.Complex64, reflect.Complex128,
		reflect.Chan, reflect.Func, reflect.UnsafePointer:
		panic("catalogtest: unsupported kind " + t.Kind().String() + " at " + path)
	default:
		panic("catalogtest: unknown kind " + t.Kind().String() + " at " + path)
	}
}

func pathHash(path string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(path))

	return h.Sum64()
}
