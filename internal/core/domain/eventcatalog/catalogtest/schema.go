package catalogtest

import (
	"fmt"
	"reflect"
	"strings"
)

// Field describes one persisted JSON member of an event.
type Field struct {
	// Name is the JSON member name.
	Name string `json:"name"`
	// Type is a short description of the JSON shape and Go type: "string", "uuid",
	// "time", "int64", "[]uuid", "map[string]any", "struct", and so on. Named enum-like
	// types keep their name ("string:Priority") so that retyping them shows up.
	Type string `json:"type"`
	// Optional is set for pointers and for members tagged omitempty or omitzero.
	Optional bool `json:"optional,omitempty"`
	// Fields lists the members of a struct, or of a struct inside a slice, array or map.
	Fields []Field `json:"fields,omitempty"`
}

// Describe returns the persisted members of the struct type t.
func Describe(t reflect.Type) []Field {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil
	}

	return describeStruct(t)
}

func describeStruct(t reflect.Type) []Field {
	var fields []Field

	for field := range t.Fields() {
		if !field.IsExported() && !field.Anonymous {
			continue
		}

		name, options := parseTag(field.Tag.Get("json"))
		if name == "-" {
			continue
		}

		if field.Anonymous && name == "" {
			if embedded := derefType(field.Type); embedded.Kind() == reflect.Struct {
				fields = append(fields, describeStruct(embedded)...)

				continue
			}
		}

		if !field.IsExported() {
			continue
		}

		if name == "" {
			name = field.Name
		}

		typeName, nested, pointer := describeType(field.Type)
		fields = append(fields, Field{
			Name:     name,
			Type:     typeName,
			Optional: pointer || options["omitempty"] || options["omitzero"],
			Fields:   nested,
		})
	}

	return fields
}

func describeType(t reflect.Type) (name string, nested []Field, pointer bool) {
	if t.Kind() == reflect.Pointer {
		name, nested, _ = describeType(t.Elem())

		return name, nested, true
	}

	switch {
	case t == timeType:
		return "time", nil, false
	case t.Kind() == reflect.Array && t.Len() == 16 && t.Elem().Kind() == reflect.Uint8:
		return "uuid", nil, false
	}

	switch t.Kind() {
	case reflect.Struct:
		return "struct", describeStruct(t), false
	case reflect.Array:
		elem, nested, pointer := describeType(t.Elem())
		if pointer {
			elem = "*" + elem
		}

		return fmt.Sprintf("[%d]%s", t.Len(), elem), nested, false
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return "bytes", nil, false
		}

		elem, nested, pointer := describeType(t.Elem())
		if pointer {
			elem = "*" + elem
		}

		return "[]" + elem, nested, false
	case reflect.Map:
		elem, nested, pointer := describeType(t.Elem())
		if pointer {
			elem = "*" + elem
		}

		return "map[" + t.Key().Kind().String() + "]" + elem, nested, false
	case reflect.Interface:
		return "any", nil, false
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64, reflect.String:
		return scalarName(t), nil, false
	case reflect.Invalid, reflect.Uintptr, reflect.Complex64, reflect.Complex128,
		reflect.Chan, reflect.Func, reflect.UnsafePointer, reflect.Pointer:
		return "unsupported:" + t.Kind().String(), nil, false
	default:
		return "unsupported:" + t.Kind().String(), nil, false
	}
}

func scalarName(t reflect.Type) string {
	kind := t.Kind().String()
	if t.Name() == kind || t.Name() == "" {
		return kind
	}

	if t.PkgPath() == "time" && t.Name() == "Duration" {
		return "duration"
	}

	return fmt.Sprintf("%s:%s", kind, t.Name())
}

func derefType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	return t
}

func parseTag(tag string) (string, map[string]bool) {
	parts := strings.Split(tag, ",")
	options := make(map[string]bool, len(parts))

	for _, option := range parts[1:] {
		options[option] = true
	}

	return parts[0], options
}

// Report lists how a current schema differs from a frozen one.
type Report struct {
	// Breaking changes can no longer read what was persisted: a removed event type or
	// member, or a member whose type changed.
	Breaking []string
	// Additive changes add event types or members. Old events still read fine.
	Additive []string
}

// Empty reports whether the two schemas are identical.
func (r Report) Empty() bool { return len(r.Breaking) == 0 && len(r.Additive) == 0 }

// Compare classifies the differences between a frozen schema and the current one. Both
// are keyed by "Stream/Event".
func Compare(frozen, current map[string][]Field) Report {
	var report Report

	for key, old := range frozen {
		now, ok := current[key]
		if !ok {
			report.Breaking = append(report.Breaking, key+": event type removed")

			continue
		}

		compareFields(&report, key, old, now)
	}

	for key := range current {
		if _, ok := frozen[key]; !ok {
			report.Additive = append(report.Additive, key+": event type added")
		}
	}

	return report
}

func compareFields(report *Report, path string, old, now []Field) {
	index := make(map[string]Field, len(now))
	for _, f := range now {
		index[f.Name] = f
	}

	seen := make(map[string]bool, len(old))

	for _, o := range old {
		seen[o.Name] = true

		n, ok := index[o.Name]

		switch {
		case !ok:
			report.Breaking = append(report.Breaking, fmt.Sprintf("%s: member %q removed or renamed", path, o.Name))
		case o.Type != n.Type:
			report.Breaking = append(report.Breaking,
				fmt.Sprintf("%s: member %q changed type from %s to %s", path, o.Name, o.Type, n.Type))
		case o.Optional != n.Optional:
			report.Additive = append(report.Additive, fmt.Sprintf("%s: member %q optionality changed", path, o.Name))
			compareFields(report, path+"."+o.Name, o.Fields, n.Fields)
		default:
			compareFields(report, path+"."+o.Name, o.Fields, n.Fields)
		}
	}

	for _, n := range now {
		if !seen[n.Name] {
			report.Additive = append(report.Additive, fmt.Sprintf("%s: member %q added", path, n.Name))
		}
	}
}
