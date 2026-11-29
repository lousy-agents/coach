package semantics

import "github.com/lousy-agents/coach/pkg/semantics/internal/engine"

// typeParameterNames are the names a function declares in its type parameter list.
func typeParameterNames(list engine.Node, source []byte) map[string]bool {
	names := map[string]bool{}
	if list == nil {
		return names
	}
	for i := 0; i < list.ChildCount(); i++ {
		for name := range declaredTypeParameters(list.Child(i), source) {
			names[name] = true
		}
	}
	return names
}

// declaredTypeParameters are the names one type parameter declaration binds, such as K and V in [K, V any].
func declaredTypeParameters(declaration engine.Node, source []byte) map[string]bool {
	names := map[string]bool{}
	if declaration.Kind() != "type_parameter_declaration" {
		return names
	}
	for i := 0; i < declaration.ChildCount(); i++ {
		if name := declaration.Child(i); name.Kind() == "identifier" {
			names[name.Utf8Text(source)] = true
		}
	}
	return names
}
