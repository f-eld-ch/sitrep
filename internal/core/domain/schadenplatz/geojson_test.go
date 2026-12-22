package schadenplatz_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/schadenplatz"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// nested returns a Feature whose properties hold arrays nested n levels deep. The document is
// n+2 levels deep: the Feature, its properties and the arrays.
func nested(n int) []byte {
	return []byte(`{"type":"Feature","geometry":null,"properties":{"a":` +
		strings.Repeat("[", n) + strings.Repeat("]", n) + `}}`)
}

// padded returns a Point of exactly size bytes.
func padded(size int) []byte {
	const head, tail = `{"type":"Point","coordinates":[1,2],"note":"`, `"}`

	return []byte(head + strings.Repeat("a", size-len(head)-len(tail)) + tail)
}

func newActiveSchadenplatz(t *testing.T) *schadenplatz.Schadenplatz {
	t.Helper()

	id := shared.SchadenplatzID(uuid.New())

	return replay(t, id, []eventsourcing.Event{created(id, "SP1", false)})
}

// The geometries that clients send, and that must keep working.
func TestSchadenplatz_SetGeometry_AcceptsGeoJSON(t *testing.T) {
	tests := []struct {
		name    string
		geoJSON string
	}{
		{"point", `{"type":"Point","coordinates":[7.4,47.0]}`},
		{"multipoint", `{"type":"MultiPoint","coordinates":[[7.4,47.0],[7.5,47.1]]}`},
		{"linestring", `{"type":"LineString","coordinates":[[7.4,47.0],[7.5,47.1]]}`},
		{"multilinestring", `{"type":"MultiLineString","coordinates":[[[7.4,47.0],[7.5,47.1]]]}`},
		{"polygon", `{"type":"Polygon","coordinates":[[[7.4,47.0],[7.5,47.0],[7.5,47.1],[7.4,47.0]]]}`},
		{"multipolygon", `{"type":"MultiPolygon","coordinates":[[[[7.4,47.0],[7.5,47.0],[7.5,47.1],[7.4,47.0]]]]}`},
		{"geometry collection", `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1,2]}]}`},
		{
			"feature",
			`{"type":"Feature","properties":{"name":"Zürich"},"geometry":{"type":"Point","coordinates":[8.54,47.37]}}`,
		},
		{"feature without geometry", `{"type":"Feature","properties":null,"geometry":null}`},
		{
			"feature collection",
			`{"type":"FeatureCollection","features":[` +
				`{"type":"Feature","properties":{},"geometry":{"type":"Point","coordinates":[8.54,47.37]}}]}`,
		},
		{"empty feature collection", `{"type":"FeatureCollection","features":[]}`},
		{"surrounding whitespace", " \n\t{\"type\":\"Point\",\"coordinates\":[1,2]}\r\n "},
		{"exponent notation", `{"type":"Point","coordinates":[-1.5E+1,2e-3,1e300]}`},
		{
			"escaped backslash before u0000 is not a NUL",
			`{"type":"Feature","geometry":null,"properties":{"a":"\\u0000"}}`,
		},
		{"surrogate pair", `{"type":"Feature","geometry":null,"properties":{"a":"\ud83d\ude00"}}`},
		{"escaped unicode and slashes", `{"type":"Feature","geometry":null,"properties":{"a":"\u00fc\/\n"}}`},
		{"deepest nesting", string(nested(62))},
		{"largest size", string(padded(schadenplatz.MaxGeoJSONSize))},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newActiveSchadenplatz(t)

			require.NoError(t, s.SetGeometry([]byte(tc.geoJSON), actor, at))

			pending := s.Root().PendingEvents()
			require.Len(t, pending, 1)
			assert.Equal(t, "GeometrySet", pending[0].EventType)
			assert.Equal(t, tc.geoJSON, string(s.GeoJSON()), "the document is stored as it was sent")
		})
	}
}

func TestSchadenplatz_SetGeometry_EmptyClears(t *testing.T) {
	for name, empty := range map[string][]byte{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			s := newActiveSchadenplatz(t)
			require.NoError(t, s.SetGeometry([]byte(`{"type":"Point","coordinates":[1,2]}`), actor, at))

			require.NoError(t, s.SetGeometry(empty, actor, at))
			assert.Empty(t, s.GeoJSON())
		})
	}
}

// What the aggregate must refuse. Every one of these would otherwise be committed as an event;
// PostgreSQL refuses most of them as jsonb, which stalls the projection of the whole system.
func TestSchadenplatz_SetGeometry_RejectsInvalidGeoJSON(t *testing.T) {
	tests := []struct {
		name    string
		geoJSON []byte
	}{
		{"not json", []byte(`not json`)},
		{"whitespace only", []byte(" \n")},
		{"truncated", []byte(`{"type":"Point","coordinates":[1,2]`)},
		{"trailing garbage", []byte(`{"type":"Point","coordinates":[1,2]} x`)},
		{"two documents", []byte(`{"type":"Point","coordinates":[1,2]}{"type":"Point","coordinates":[1,2]}`)},
		{"single quotes", []byte(`{'type':'Point'}`)},
		{"json null", []byte(`null`)},
		{"json array", []byte(`[]`)},
		{"json string", []byte(`"Point"`)},
		{"json number", []byte(`42`)},
		{"no type", []byte(`{}`)},
		{"no type but coordinates", []byte(`{"coordinates":[1,2]}`)},
		{"unknown type", []byte(`{"type":"Circle","coordinates":[1,2]}`)},
		{"type is not a string", []byte(`{"type":5}`)},
		{"type is null", []byte(`{"type":null}`)},
		{"type member in other case", []byte(`{"TYPE":"Point","coordinates":[1,2]}`)},
		{"type in other case", []byte(`{"type":"point","coordinates":[1,2]}`)},
		{"point without coordinates", []byte(`{"type":"Point"}`)},
		{"point with null coordinates", []byte(`{"type":"Point","coordinates":[null,null]}`)},
		{"point with one null", []byte(`{"type":"Point","coordinates":[1,null]}`)},
		{"linestring with one position", []byte(`{"type":"LineString","coordinates":[[1,2]]}`)},
		{"polygon ring with one position", []byte(`{"type":"Polygon","coordinates":[[[1,2]]]}`)},
		{"polygon ring with three positions", []byte(`{"type":"Polygon","coordinates":[[[1,2],[3,4],[1,2]]]}`)},
		{"polygon ring not closed", []byte(`{"type":"Polygon","coordinates":[[[1,2],[3,4],[5,6],[7,8]]]}`)},
		{"point with one number", []byte(`{"type":"Point","coordinates":[1]}`)},
		{"point with text coordinates", []byte(`{"type":"Point","coordinates":["a","b"]}`)},
		{"linestring with flat coordinates", []byte(`{"type":"LineString","coordinates":[1,2]}`)},
		{"polygon with too little nesting", []byte(`{"type":"Polygon","coordinates":[[1,2]]}`)},
		{"feature without geometry member", []byte(`{"type":"Feature","properties":{}}`)},
		{
			"feature with a feature as geometry",
			[]byte(`{"type":"Feature","geometry":{"type":"Feature","geometry":null}}`),
		},
		{"feature with invalid geometry", []byte(`{"type":"Feature","geometry":{"type":"Point"}}`)},
		{"feature collection without features", []byte(`{"type":"FeatureCollection"}`)},
		{"feature collection with numeric features", []byte(`{"type":"FeatureCollection","features":42}`)},
		{"feature collection with a non-feature", []byte(`{"type":"FeatureCollection","features":[42]}`)},
		{
			"feature collection with a geometry member",
			[]byte(`{"type":"FeatureCollection","features":[{"type":"Point","coordinates":[1,2]}]}`),
		},
		{"geometry collection without geometries", []byte(`{"type":"GeometryCollection"}`)},
		{
			"geometry collection with invalid geometry",
			[]byte(`{"type":"GeometryCollection","geometries":[{"type":"Point"}]}`),
		},

		{"nul escape in a value", []byte(`{"type":"Feature","geometry":null,"properties":{"a":"x\u0000y"}}`)},
		{"nul escape in a key", []byte(`{"type":"Feature","geometry":null,"properties":{"a\u0000":1}}`)},
		{
			"nul escape after escaped backslash",
			[]byte(`{"type":"Feature","geometry":null,"properties":{"a":"\\\u0000"}}`),
		},
		{"raw nul byte", []byte("{\"type\":\"Feature\",\"geometry\":null,\"properties\":{\"a\":\"x\x00y\"}}")},
		{"lone high surrogate", []byte(`{"type":"Feature","geometry":null,"properties":{"a":"\ud800"}}`)},
		{"lone low surrogate", []byte(`{"type":"Feature","geometry":null,"properties":{"a":"\udc00"}}`)},
		{"high surrogate before text", []byte(`{"type":"Feature","geometry":null,"properties":{"a":"\ud800x"}}`)},
		{
			"high surrogate before other escape",
			[]byte(`{"type":"Feature","geometry":null,"properties":{"a":"\ud800\u0041"}}`),
		},
		{
			"high surrogate before high surrogate",
			[]byte(`{"type":"Feature","geometry":null,"properties":{"a":"\ud800\ud800\udc00"}}`),
		},
		{"invalid utf-8", []byte("{\"type\":\"Feature\",\"geometry\":null,\"properties\":{\"a\":\"\xff\"}}")},

		{"exponent beyond float64", []byte(`{"type":"Point","coordinates":[1e400,0]}`)},
		{"huge exponent", []byte(`{"type":"Point","coordinates":[1e999999,0]}`)},
		{"huge exponent on zero", []byte(`{"type":"Point","coordinates":[0e99999999999,0]}`)},
		{"huge negative exponent", []byte(`{"type":"Point","coordinates":[1e-99999999999,0]}`)},
		{"small negative exponent out of range", []byte(`{"type":"Point","coordinates":[1e-401,0]}`)},
		{"very long number", []byte(`{"type":"Point","coordinates":[1` + strings.Repeat("0", 70) + `,0]}`)},
		{"very long fraction", []byte(`{"type":"Point","coordinates":[0.` + strings.Repeat("1", 70) + `,0]}`)},

		{"nested too deep", nested(63)},
		{"nested beyond what json parses", nested(20000)},

		{"too large", padded(schadenplatz.MaxGeoJSONSize + 1)},
		{"far too large", padded(4 * schadenplatz.MaxGeoJSONSize)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			valid := []byte(`{"type":"Point","coordinates":[7.4,47.0]}`)

			s := newActiveSchadenplatz(t)
			require.NoError(t, s.SetGeometry(valid, actor, at))
			s.Root().ClearPending()

			err := s.SetGeometry(tc.geoJSON, actor, at)
			require.ErrorIs(t, err, shared.ErrInvalidInput)

			var ve shared.ValidationError
			require.ErrorAs(t, err, &ve)
			assert.Equal(t, "geoJson", ve.Field)

			assert.Empty(t, s.Root().PendingEvents(), "a rejected geometry must not become an event")
			assert.Equal(t, valid, s.GeoJSON(), "a rejected geometry must not replace the stored one")
		})
	}
}

func TestSchadenplatz_SetGeometry_MergedBeforeInvalid(t *testing.T) {
	id := shared.SchadenplatzID(uuid.New())
	defaultID := shared.SchadenplatzID(uuid.New())

	s := replay(t, id, []eventsourcing.Event{created(id, "SP1", false)})
	require.NoError(t, s.MergeIntoDefault(defaultID, actor, at))
	s.Root().ClearPending()

	err := s.SetGeometry([]byte(`not json`), actor, at)
	require.ErrorIs(t, err, shared.ErrSchadenplatzMerged)
}
