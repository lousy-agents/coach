package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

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

// tsResultShape reads what decl declares it returns, and infers nothing: no annotation is undeclared, `void` is none,
// and any other type, Promise<void> and undefined included, is a value.
func tsResultShape(decl engine.Node, source []byte) resultShape {
	if tsAnnotatedType(decl.ChildByFieldName("return_type")) == nil {
		return resultShapeUndeclared
	}
	if tsDeclaresVoidReturn(decl, source) {
		return resultShapeNone
	}
	return resultShapeValue
}

// tsDeclaresVoidReturn reports whether decl's return type annotation is
// exactly void. Promise<void>, undefined and a missing annotation are not.
func tsDeclaresVoidReturn(decl engine.Node, source []byte) bool {
	annotation := decl.ChildByFieldName("return_type")
	declared := tsAnnotatedType(annotation)
	return declared != nil && declared.Kind() == "predefined_type" && declared.Utf8Text(source) == "void"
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
