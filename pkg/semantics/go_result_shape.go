package semantics

import "github.com/lousy-agents/coach/pkg/semantics/internal/engine"

// goResultShape reads what decl returns from its result list: nothing, or only values of the type `error`, is a function
// that has no value to hand back; any other result is a value.
func goResultShape(decl engine.Node, source []byte) resultShape {
	result := decl.ChildByFieldName("result")
	if result == nil || goIsErrorType(result, source) {
		return resultShapeNone
	}
	if result.Kind() != "parameter_list" {
		return resultShapeValue
	}
	for i := 0; i < result.ChildCount(); i++ {
		if declaration := result.Child(i); declaration.Kind() == "parameter_declaration" && !goIsErrorType(declaration.ChildByFieldName("type"), source) {
			return resultShapeValue
		}
	}
	return resultShapeNone
}

func goIsErrorType(node engine.Node, source []byte) bool {
	return node != nil && node.Kind() == "type_identifier" && node.Utf8Text(source) == "error"
}
