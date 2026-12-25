package doctor_test

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// schemaDifferences compares the schema with the Go types below doctor.Report: the root and one $defs entry for each
// struct and each string type.
func schemaDifferences(schema reportSchema, constants map[string][]string, bounds map[string]map[string]any) []string {
	mirror := &schemaMirror{schema: schema, constants: constants, bounds: bounds, bounded: map[string]bool{},
		seen: map[string]bool{"Report": true}}
	mirror.compareStruct(reflect.TypeFor[doctor.Report](), schema)
	for name := range fieldsOf(schema["$defs"]) {
		if !mirror.seen[name] {
			mirror.differ(name, "is in $defs and no report field uses it")
		}
	}
	for at := range bounds {
		if !mirror.bounded[at] {
			mirror.differ(at, "is not in the schema")
		}
	}
	return mirror.differences
}

type schemaMirror struct {
	schema      reportSchema
	constants   map[string][]string
	bounds      map[string]map[string]any
	bounded     map[string]bool
	seen        map[string]bool
	differences []string
}

func (m *schemaMirror) differ(at, format string, args ...any) {
	m.differences = append(m.differences, at+": "+fmt.Sprintf(format, args...))
}

func (m *schemaMirror) compareStruct(t reflect.Type, node map[string]any) {
	if node["type"] != "object" || node["additionalProperties"] != false {
		m.differ(t.Name(), "want type object and additionalProperties false")
	}
	m.compareBounds(t.Name(), node)
	properties := fieldsOf(node["properties"])
	var names, required []string
	for i := range t.NumField() {
		field := t.Field(i)
		name, options, _ := strings.Cut(field.Tag.Get("json"), ",")
		names = append(names, name)
		if options == "" {
			required = append(required, name)
		}
		property := fieldsOf(properties[name])
		if text, _ := property["description"].(string); text == "" {
			m.differ(t.Name()+"."+name, "has no description")
		}
		m.compareValue(t.Name()+"."+name, field.Type, property)
	}
	if got := namesOf(properties); !sameSet(got, names) {
		m.differ(t.Name(), "the properties are %q, want %q", got, names)
	}
	if got := textItems(node["required"]); !sameSet(got, required) {
		m.differ(t.Name(), "the required fields are %q, want %q", got, required)
	}
}
