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
func tsDeclaredOutParameters(decl engine.Node, source []byte) map[string]bool {
	if !tsDeclaresVoidReturn(decl, source) {
		return nil
	}
	formal := decl.ChildByFieldName("parameters")
	if formal == nil {
		return nil
	}
	outputs := map[string]bool{}
	for i := 0; i < formal.ChildCount(); i++ {
		parameter := formal.Child(i)
		name, ok := tsFormalParameterIdentifierName(parameter, source)
		if ok && tsDeclaresMutableType(parameter, source) {
			outputs[name] = true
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

// tsDeclaresMutableType reports whether parameter carries a type annotation
// that does not declare the value readonly.
func tsDeclaresMutableType(parameter engine.Node, source []byte) bool {
	declared := tsAnnotatedType(parameter.ChildByFieldName("type"))
	return declared != nil && !tsTypeIsReadonly(declared, source)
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
