package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// tsReadonlyTypeNames are the declared types that promise the caller a value
// is not written to, so a mutation of such a parameter contradicts its
// contract rather than being its purpose.
var tsReadonlyTypeNames = map[string]bool{
	"Readonly":      true,
	"ReadonlyArray": true,
	"ReadonlyMap":   true,
	"ReadonlySet":   true,
}

// tsDeclaredMutableType returns the type parameter's annotation declares,
// without the parentheses around it, or nil when parameter has no annotation
// or the annotation declares the value readonly.
func tsDeclaredMutableType(parameter engine.Node, source []byte) engine.Node {
	declared := tsWithoutParentheses(tsAnnotatedType(parameter.ChildByFieldName("type")))
	if declared == nil || tsTypeIsReadonly(declared, source) {
		return nil
	}
	return declared
}

// tsWithoutParentheses returns the type that declared wraps in any number of
// parentheses, which declare the same type as the one inside, or declared
// itself when it has none.
func tsWithoutParentheses(declared engine.Node) engine.Node {
	for declared != nil && declared.Kind() == "parenthesized_type" {
		declared = tsInnerType(declared)
	}
	return declared
}

// tsInnerType returns the child of a parenthesized_type between its parentheses.
func tsInnerType(parenthesized engine.Node) engine.Node {
	for i := 0; i < parenthesized.ChildCount(); i++ {
		if child := parenthesized.Child(i); child.Kind() != "(" && child.Kind() != ")" {
			return child
		}
	}
	return nil
}

// tsTypeIsReadonly reports whether declared is a readonly modifier type
// (readonly string[]), one of the readonly utility types, or a union or an
// intersection with such a type among its members, in parentheses or not. The
// grammar groups readonly over a whole union in one spelling and over one
// member in another, so a parameter is read as readonly when any member is.
func tsTypeIsReadonly(declared engine.Node, source []byte) bool {
	declared = tsWithoutParentheses(declared)
	if declared == nil {
		return false
	}
	switch declared.Kind() {
	case "readonly_type":
		return true
	case "union_type", "intersection_type":
		return tsAnyMemberReadonly(declared, source)
	}
	return tsIsReadonlyUtilityType(declared, source)
}

func tsAnyMemberReadonly(composite engine.Node, source []byte) bool {
	for i := 0; i < composite.ChildCount(); i++ {
		if tsTypeIsReadonly(composite.Child(i), source) {
			return true
		}
	}
	return false
}

// tsIsReadonlyUtilityType reports whether declared is a generic reference
// whose type name, its first child, is one of tsReadonlyTypeNames.
func tsIsReadonlyUtilityType(declared engine.Node, source []byte) bool {
	if declared.Kind() != "generic_type" || declared.ChildCount() == 0 {
		return false
	}
	return tsReadonlyTypeNames[declared.Child(0).Utf8Text(source)]
}
