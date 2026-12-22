package schadenplatz

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"unicode/utf8"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
)

// MaxGeoJSONSize is the largest GeoJSON document, in bytes, that SetGeometry accepts.
// The document becomes part of an event and of a read-model column, so it must not be unbounded.
const MaxGeoJSONSize = 1 << 20

const (
	// maxGeoJSONDepth is how deep arrays and objects may be nested. GeoJSON needs a handful of
	// levels; the PostgreSQL jsonb parser recurses once per level and fails when the stack runs out.
	maxGeoJSONDepth = 64
	// maxNumberLength and maxNumberExponent keep every number within what a PostgreSQL numeric
	// holds. A coordinate never needs more.
	maxNumberLength   = 64
	maxNumberExponent = 400
)

// geoJSONTypes are the values of the "type" member of a GeoJSON object (RFC 7946).
var geoJSONTypes = map[string]bool{
	"Point": true, "MultiPoint": true, "LineString": true, "MultiLineString": true,
	"Polygon": true, "MultiPolygon": true, "GeometryCollection": true,
	"Feature": true, "FeatureCollection": true,
}

func invalidGeoJSON(message string) error {
	return shared.ValidationError{Field: "geoJson", Message: message}
}

// validateGeoJSON checks that geoJSON is safe to store as an event and in the jsonb column of the
// read model: a GeoJSON geometry, Feature or FeatureCollection of limited size, that PostgreSQL
// accepts as jsonb. An empty value is valid and clears the geometry.
//
// The projection handlers write the document to the read model after the event is committed, so
// a document that the database refuses would stall the projection instead of failing the command.
func validateGeoJSON(geoJSON []byte) error {
	if len(geoJSON) == 0 {
		return nil
	}

	if len(geoJSON) > MaxGeoJSONSize {
		return invalidGeoJSON(fmt.Sprintf("must not exceed %d bytes", MaxGeoJSONSize))
	}

	if !utf8.Valid(geoJSON) || !json.Valid(geoJSON) {
		return invalidGeoJSON("must be valid JSON")
	}

	if err := checkJSONLexemes(geoJSON); err != nil {
		return err
	}

	// Decoding into a map matches the member name exactly, as PostgreSQL and GeoJSON readers do.
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(geoJSON, &doc); err != nil || !isGeoJSONType(doc["type"]) {
		return invalidGeoJSON("must be a GeoJSON geometry, Feature or FeatureCollection")
	}

	return nil
}

func isGeoJSONType(raw json.RawMessage) bool {
	var typ string

	return json.Unmarshal(raw, &typ) == nil && geoJSONTypes[typ]
}

// checkJSONLexemes walks JSON text that is already known to be well-formed and refuses what
// PostgreSQL does not accept in a jsonb value although it is valid JSON: the escape \u0000,
// unpaired surrogate escapes, numbers beyond the range of a numeric, and nesting that is too deep.
func checkJSONLexemes(raw []byte) error {
	depth := 0

	for i := 0; i < len(raw); {
		switch c := raw[i]; {
		case c == '"':
			end, err := checkJSONString(raw, i)
			if err != nil {
				return err
			}

			i = end
		case c == '{' || c == '[':
			depth++
			if depth > maxGeoJSONDepth {
				return invalidGeoJSON(fmt.Sprintf("must not be nested deeper than %d levels", maxGeoJSONDepth))
			}

			i++
		case c == '}' || c == ']':
			depth--
			i++
		case c == '-' || '0' <= c && c <= '9':
			end := i + 1
			for end < len(raw) && isNumberByte(raw[end]) {
				end++
			}

			if !numberInRange(raw[i:end]) {
				return invalidGeoJSON("contains a number out of range")
			}

			i = end
		default:
			i++
		}
	}

	return nil
}

// checkJSONString checks the string that starts with the quote at raw[start] and returns the
// index after its closing quote.
func checkJSONString(raw []byte, start int) (int, error) {
	i := start + 1

	for i < len(raw) {
		switch raw[i] {
		case '"':
			return i + 1, nil
		case '\\':
			if i+1 >= len(raw) || raw[i+1] != 'u' {
				i += 2

				continue
			}

			next, err := checkUnicodeEscape(raw, i)
			if err != nil {
				return 0, err
			}

			i = next
		default:
			i++
		}
	}

	return len(raw), nil
}

// checkUnicodeEscape checks the \uXXXX escape at raw[i] (and the low surrogate that must follow
// a high one) and returns the index after it.
func checkUnicodeEscape(raw []byte, i int) (int, error) {
	unit, ok := hexUnit(raw, i+2)
	if !ok {
		return 0, invalidGeoJSON("must be valid JSON")
	}

	switch {
	case unit == 0:
		return 0, invalidGeoJSON(`must not contain the NUL escape \u0000`)
	case isHighSurrogate(unit):
		low, ok := hexUnit(raw, i+8)
		if !ok || raw[i+6] != '\\' || raw[i+7] != 'u' || !isLowSurrogate(low) {
			return 0, invalidGeoJSON("must not contain an unpaired surrogate escape")
		}

		return i + 12, nil
	case isLowSurrogate(unit):
		return 0, invalidGeoJSON("must not contain an unpaired surrogate escape")
	}

	return i + 6, nil
}

// hexUnit reads the four hex digits at raw[i:i+4].
func hexUnit(raw []byte, i int) (rune, bool) {
	if i+4 > len(raw) {
		return 0, false
	}

	v, err := strconv.ParseUint(string(raw[i:i+4]), 16, 16)

	return rune(v), err == nil
}

func isHighSurrogate(r rune) bool { return 0xD800 <= r && r <= 0xDBFF }
func isLowSurrogate(r rune) bool  { return 0xDC00 <= r && r <= 0xDFFF }

func isNumberByte(c byte) bool {
	return '0' <= c && c <= '9' || c == '.' || c == '-' || c == '+' || c == 'e' || c == 'E'
}

// numberInRange reports whether a JSON number is short, finite as a float64 and has a modest
// exponent, so that PostgreSQL stores it as a numeric.
func numberInRange(number []byte) bool {
	if len(number) > maxNumberLength {
		return false
	}

	if _, err := strconv.ParseFloat(string(number), 64); err != nil {
		return false
	}

	if i := bytes.IndexAny(number, "eE"); i >= 0 {
		exp, err := strconv.Atoi(string(number[i+1:]))

		return err == nil && -maxNumberExponent <= exp && exp <= maxNumberExponent
	}

	return true
}
