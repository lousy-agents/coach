package projectmodel

import (
	"cmp"
	"fmt"
	"slices"
)

// functionValueBounds collects the calls through a function value that a source reaches on the search graph, each
// with the first source that reaches it. Sources are searched in name order, so that is the first by name. A call
// reached only through the required layer is not on that graph, so it is not collected.
type functionValueBounds struct {
	calls   map[string][]string
	reached map[functionValueCall]string
}

type functionValueCall struct {
	path   string
	caller string
}

func (f *functionValueBounds) reachedFrom(source string, parents map[string]string) {
	for node := range parents {
		for _, path := range f.calls[node] {
			f.note(functionValueCall{path: path, caller: node}, source)
		}
	}
}

func (f *functionValueBounds) note(call functionValueCall, source string) {
	if f.reached == nil {
		f.reached = map[functionValueCall]string{}
	}
	if _, seen := f.reached[call]; !seen {
		f.reached[call] = source
	}
}

// diagnostics are one DiagLayerBypassFunctionValueNotFollowed per call, sorted by position.
func (f *functionValueBounds) diagnostics() []Diagnostic {
	calls := make([]functionValueCall, 0, len(f.reached))
	for call := range f.reached {
		calls = append(calls, call)
	}
	slices.SortFunc(calls, func(a, b functionValueCall) int {
		return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.caller, b.caller))
	})
	diagnostics := make([]Diagnostic, 0, len(calls))
	for _, call := range calls {
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagLayerBypassFunctionValueNotFollowed,
			Path:    call.path,
			Message: fmt.Sprintf("a call through a function value in %s, reached from %s", call.caller, f.reached[call]),
		})
	}
	return diagnostics
}
