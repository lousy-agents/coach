package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// predeclaredTypeNames are the type names a result can name without belonging to the package.
var predeclaredTypeNames = functionSet(
	"any", "bool", "byte", "comparable", "complex64", "complex128", "error", "float32", "float64",
	"int", "int8", "int16", "int32", "int64", "rune", "string", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
)

// returnsOwnType reports whether a function's first result is a type of the package it is declared in: an unqualified
// type name that is neither predeclared nor a type parameter of the function, alone or as a pointer to it, with or
// without type arguments. A type parameter names whatever type the caller passes, so it is not a type of the package.
func returnsOwnType(decl engine.Node, source []byte) bool {
	result := decl.ChildByFieldName("result")
	if result == nil {
		return false
	}
	own := ownTypeNames{typeParameters: typeParameterNames(decl.ChildByFieldName("type_parameters"), source), source: source}
	if result.Kind() == "parameter_list" {
		first := firstParameterType(result)
		return first != nil && own.names(first)
	}
	return own.names(result)
}

// typeParameterNames are the names a function declares in its type parameter list.
func typeParameterNames(list engine.Node, source []byte) map[string]bool {
	names := map[string]bool{}
	if list == nil {
		return names
	}
	for i := 0; i < list.ChildCount(); i++ {
		declaration := list.Child(i)
		if declaration.Kind() != "type_parameter_declaration" {
			continue
		}
		for j := 0; j < declaration.ChildCount(); j++ {
			if name := declaration.Child(j); name.Kind() == "identifier" {
				names[name.Utf8Text(source)] = true
			}
		}
	}
	return names
}

func firstParameterType(params engine.Node) engine.Node {
	count := params.ChildCount()
	for i := 0; i < count; i++ {
		if decl := params.Child(i); decl.Kind() == "parameter_declaration" {
			return decl.ChildByFieldName("type")
		}
	}
	return nil
}

type ownTypeNames struct {
	typeParameters map[string]bool
	source         []byte
}

func (o ownTypeNames) names(n engine.Node) bool {
	switch n.Kind() {
	case "type_identifier":
		name := n.Utf8Text(o.source)
		return !predeclaredTypeNames[name] && !o.typeParameters[name]
	case "pointer_type":
		return o.names(pointedType(n))
	case "generic_type":
		return o.names(n.ChildByFieldName("type"))
	}
	return false
}

func pointedType(pointer engine.Node) engine.Node {
	count := pointer.ChildCount()
	for i := 0; i < count; i++ {
		if child := pointer.Child(i); child.Kind() != "*" {
			return child
		}
	}
	return pointer
}
