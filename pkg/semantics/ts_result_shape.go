package semantics

import "github.com/lousy-agents/coach/pkg/semantics/internal/engine"

// tsResultShape reads what decl declares it returns, and infers nothing: no annotation is undeclared, `void` and
// Promise<void> are none, and any other type, undefined included, is a value. Promise<void> is no result for the
// advice only; it is not a declared out-parameter, which tsDeclaresVoidReturn keeps to exactly `void`.
func tsResultShape(decl engine.Node, source []byte) resultShape {
	declared := tsAnnotatedType(decl.ChildByFieldName("return_type"))
	switch {
	case declared == nil:
		return resultShapeUndeclared
	case tsDeclaresVoidReturn(decl, source), tsIsPromiseOfVoid(declared, source):
		return resultShapeNone
	}
	return resultShapeValue
}

// tsIsPromiseOfVoid reports whether declared is exactly Promise<void>.
func tsIsPromiseOfVoid(declared engine.Node, source []byte) bool {
	name := declared.ChildByFieldName("name")
	arguments := declared.ChildByFieldName("type_arguments")
	if name == nil || arguments == nil || name.Utf8Text(source) != "Promise" {
		return false
	}
	var typeArguments []engine.Node
	for i := 0; i < arguments.ChildCount(); i++ {
		if child := arguments.Child(i); child.Kind() != "<" && child.Kind() != ">" {
			typeArguments = append(typeArguments, child)
		}
	}
	return len(typeArguments) == 1 && typeArguments[0].Utf8Text(source) == "void"
}
