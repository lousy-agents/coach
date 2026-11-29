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

// tsDeclaredOutParameters names the identifier-bound parameters of decl that
// are declared outputs: decl's own return type is declared and is void, so
// the parameter is the only way to hand a result back, and the parameter has
// a declared type that is not readonly. Every judgment is on syntax decl
// itself carries; a missing return type or a missing parameter type is never
// inferred, and the parameter is left out.
func tsDeclaredOutParameters(decl engine.Node, source []byte) map[string]tsDeclaredOutParameter {
	if !tsDeclaresVoidReturn(decl, source) {
		return nil
	}
	formal := decl.ChildByFieldName("parameters")
	if formal == nil {
		return nil
	}
	outputs := map[string]tsDeclaredOutParameter{}
	for i := 0; i < formal.ChildCount(); i++ {
		parameter := formal.Child(i)
		name, ok := tsFormalParameterIdentifierName(parameter, source)
		if !ok {
			continue
		}
		if declared := tsDeclaredMutableType(parameter, source); declared != nil {
			outputs[name] = tsDeclaredOutParameter{readonlyMembers: tsReadonlyMembers(declared, source)}
		}
	}
	return outputs
}

// tsDeclaresVoidReturn reports whether decl's return type annotation is
// exactly void. Promise<void>, undefined and a missing annotation are not.
func tsDeclaresVoidReturn(decl engine.Node, source []byte) bool {
	annotation := decl.ChildByFieldName("return_type")
	declared := tsAnnotatedType(annotation)
	return declared != nil && declared.Kind() == "predefined_type" && declared.Utf8Text(source) == "void"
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

// tsAnnotatedType returns the type inside a type_annotation node, past its
// colon, or nil when annotation is nil or holds none.
func tsAnnotatedType(annotation engine.Node) engine.Node {
	if annotation == nil {
		return nil
	}
	for i := 0; i < annotation.ChildCount(); i++ {
		if child := annotation.Child(i); child.Kind() != ":" {
			return child
		}
	}
	return nil
}

// tsTypeIsReadonly reports whether declared is a readonly modifier type
// (readonly string[]) or one of the readonly utility types.
func tsTypeIsReadonly(declared engine.Node, source []byte) bool {
	return declared.Kind() == "readonly_type" || tsIsReadonlyUtilityType(declared, source)
}

// tsIsReadonlyUtilityType reports whether declared is a generic reference
// whose type name, its first child, is one of tsReadonlyTypeNames.
func tsIsReadonlyUtilityType(declared engine.Node, source []byte) bool {
	if declared.Kind() != "generic_type" || declared.ChildCount() == 0 {
		return false
	}
	return tsReadonlyTypeNames[declared.Child(0).Utf8Text(source)]
}
