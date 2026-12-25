package doctor_test

import "reflect"

func (m *schemaMirror) compareValue(at string, t reflect.Type, node map[string]any) {
	if t.Kind() == reflect.Pointer {
		m.compareValue(at, t.Elem(), node)
		return
	}
	m.compareBounds(at, node)
	switch {
	case t.Kind() == reflect.Slice:
		m.wantType(at, node, "array")
		m.compareValue(at+"[]", t.Elem(), fieldsOf(node["items"]))
	case t.Kind() == reflect.Struct, t.Kind() == reflect.String && t.Name() != "string":
		m.compareNamed(at, t, node)
	case t.Kind() == reflect.String:
		m.wantType(at, node, "string")
	case t.Kind() == reflect.Bool:
		m.wantType(at, node, "boolean")
	default:
		m.wantType(at, node, "integer")
	}
}

func (m *schemaMirror) wantType(at string, node map[string]any, want string) {
	if node["type"] != want {
		m.differ(at, "the type is %v, want %s", node["type"], want)
	}
}

func (m *schemaMirror) compareNamed(at string, t reflect.Type, node map[string]any) {
	m.compareReference(at, node, t.Name())
	if m.seen[t.Name()] {
		return
	}
	m.seen[t.Name()] = true
	definition := fieldsOf(fieldsOf(m.schema["$defs"])[t.Name()])
	if t.Kind() == reflect.Struct {
		m.compareStruct(t, definition)
		return
	}
	m.wantType(t.Name(), definition, "string")
	if got, want := textItems(definition["enum"]), m.constants[t.Name()]; !sameSet(got, want) || len(want) == 0 {
		m.differ(t.Name(), "the enum is %q, want %q", got, want)
	}
}
