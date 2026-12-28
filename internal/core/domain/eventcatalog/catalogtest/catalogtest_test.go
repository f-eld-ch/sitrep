package catalogtest_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog/catalogtest"
)

type sample struct {
	ID       [16]byte          `json:"id"`
	Name     string            `json:"name"`
	Note     *string           `json:"note"`
	At       time.Time         `json:"at,omitzero"`
	Tags     []string          `json:"tags"`
	Props    map[string]any    `json:"props"`
	Nested   inner             `json:"nested"`
	Points   [][2]float64      `json:"points"`
	Skipped  string            `json:"-"`
	Counters map[string]uint64 `json:"counters"`

	hidden string
}

type inner struct {
	Count int64 `json:"count"`
}

func TestFill_IsDeterministicAndPopulatesEveryExportedMember(t *testing.T) {
	t.Parallel()

	first := catalogtest.Fill(reflect.TypeFor[sample]()).Interface().(sample)
	second := catalogtest.Fill(reflect.TypeFor[sample]()).Interface().(sample)

	assert.Equal(t, first, second)
	assert.NotEqual(t, [16]byte{}, first.ID)
	assert.NotEmpty(t, first.Name)
	require.NotNil(t, first.Note)
	assert.False(t, first.At.IsZero())
	assert.Len(t, first.Tags, 1)
	assert.Len(t, first.Props, 1)
	assert.NotZero(t, first.Nested.Count)
	assert.Len(t, first.Points, 1)
	assert.Len(t, first.Counters, 1)
	assert.Empty(t, first.hidden)
}

func TestDescribe_UsesPersistedNamesAndShapes(t *testing.T) {
	t.Parallel()

	fields := catalogtest.Describe(reflect.TypeFor[sample]())

	byName := map[string]catalogtest.Field{}
	for _, f := range fields {
		byName[f.Name] = f
	}

	assert.NotContains(t, byName, "Skipped")
	assert.NotContains(t, byName, "hidden")
	assert.Equal(t, "uuid", byName["id"].Type)
	assert.Equal(t, "string", byName["name"].Type)
	assert.True(t, byName["note"].Optional, "pointers are optional")
	assert.Equal(t, "time", byName["at"].Type)
	assert.True(t, byName["at"].Optional, "omitzero is optional")
	assert.Equal(t, "[]string", byName["tags"].Type)
	assert.Equal(t, "map[string]any", byName["props"].Type)
	assert.Equal(t, "struct", byName["nested"].Type)
	require.Len(t, byName["nested"].Fields, 1)
	assert.Equal(t, "int64", byName["nested"].Fields[0].Type)
	assert.Equal(t, "[][2]float64", byName["points"].Type)
}

func TestCompare_ClassifiesChanges(t *testing.T) {
	t.Parallel()

	frozen := map[string][]catalogtest.Field{
		"A/One": {{Name: "x", Type: "string"}, {Name: "y", Type: "int"}},
		"A/Two": {{Name: "z", Type: "uuid"}},
	}

	t.Run("identical", func(t *testing.T) {
		t.Parallel()

		assert.True(t, catalogtest.Compare(frozen, frozen).Empty())
	})

	t.Run("additions are additive", func(t *testing.T) {
		t.Parallel()

		current := map[string][]catalogtest.Field{
			"A/One":   {{Name: "x", Type: "string"}, {Name: "y", Type: "int"}, {Name: "w", Type: "bool"}},
			"A/Two":   {{Name: "z", Type: "uuid"}},
			"A/Three": {{Name: "q", Type: "string"}},
		}
		report := catalogtest.Compare(frozen, current)

		assert.Empty(t, report.Breaking)
		assert.Len(t, report.Additive, 2)
	})

	t.Run("removal, rename and retyping are breaking", func(t *testing.T) {
		t.Parallel()

		current := map[string][]catalogtest.Field{
			"A/One": {{Name: "x2", Type: "string"}, {Name: "y", Type: "string"}},
		}
		report := catalogtest.Compare(frozen, current)

		assert.Len(t, report.Breaking, 3, "x removed, y retyped, and event A/Two removed: %v", report.Breaking)
		assert.Len(t, report.Additive, 1, "the new member x2 is additive: %v", report.Additive)
	})
}
