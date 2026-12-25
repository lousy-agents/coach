package doctor_test

import (
	"reflect"
	"slices"
	"strings"
)

// typeKeywords are the ones the mirror reads itself; every other keyword narrows a value.
var typeKeywords = []string{"$schema", "$id", "title", "description", "$defs", "$ref", "type", "properties", "required",
	"additionalProperties", "items"}

// compareReference checks a reference to a $defs entry, which alone says what the value is.
func (m *schemaMirror) compareReference(at string, node map[string]any, name string) {
	if node["$ref"] != "#/$defs/"+name {
		m.differ(at, "refers to %v, want #/$defs/%s", node["$ref"], name)
	}
	for keyword := range node {
		if keyword != "$ref" && keyword != "description" {
			m.differ(at, "has %s beside its reference", keyword)
		}
	}
}

func (m *schemaMirror) compareBounds(at string, node map[string]any) {
	m.bounded[at] = true
	got := map[string]any{}
	for keyword, value := range node {
		if !slices.Contains(typeKeywords, keyword) {
			got[keyword] = plainSchemaValue(value)
		}
	}
	want := map[string]any{}
	for keyword, value := range m.bounds[at] {
		want[keyword] = plainSchemaValue(value)
	}
	if !reflect.DeepEqual(got, want) {
		m.differ(at, "the bounds are %v, want %v", got, want)
	}
}

// plainSchemaValue writes a bound as encoding/json decodes one, with lists of strings, whose order means nothing in
// the keywords the schema uses, sorted.
func plainSchemaValue(value any) any {
	switch v := value.(type) {
	case int:
		return float64(v)
	case map[string]any:
		plain := make(map[string]any, len(v))
		for key, field := range v {
			plain[key] = plainSchemaValue(field)
		}
		return plain
	case []any:
		return plainSchemaList(v)
	}
	return value
}

func plainSchemaList(list []any) []any {
	plain := make([]any, 0, len(list))
	for _, item := range list {
		plain = append(plain, plainSchemaValue(item))
	}
	slices.SortStableFunc(plain, func(a, b any) int {
		left, _ := a.(string)
		right, _ := b.(string)
		return strings.Compare(left, right)
	})
	return plain
}
