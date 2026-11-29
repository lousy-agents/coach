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
// type name that is not predeclared, alone or as a pointer to it, with or without type arguments.
func returnsOwnType(result engine.Node, source []byte) bool {
	if result == nil {
		return false
	}
	if result.Kind() == "parameter_list" {
		first := firstParameterType(result)
		return first != nil && namesOwnType(first, source)
	}
	return namesOwnType(result, source)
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

func namesOwnType(n engine.Node, source []byte) bool {
	switch n.Kind() {
	case "type_identifier":
		return !predeclaredTypeNames[n.Utf8Text(source)]
	case "pointer_type":
		return namesOwnType(pointedType(n), source)
	case "generic_type":
		return namesOwnType(n.ChildByFieldName("type"), source)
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
