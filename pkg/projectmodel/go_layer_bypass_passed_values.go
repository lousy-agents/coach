package projectmodel

import (
	"cmp"
	"fmt"
	"slices"
)

// passedValueBounds collects the calls that hand a function value to code outside the roots, which a source reaches
// on the search graph and whose handed function reaches a sink there. The callee is not walked, so a route from the call
// to the sink is unseen; the call is a stated bound, as a call through a function value is.
type passedValueBounds struct {
	calls     map[string][]PassedFunctionValue
	adjacency map[string][]string
	sinks     map[string]bool
	exempt    map[string]bool
	reached   map[functionValueCall]string
	reaches   map[string]bool
}

func newPassedValueBounds(calls map[string][]PassedFunctionValue, adjacency map[string][]string, sinks []string, sources []string, requiredLayer map[string]bool) passedValueBounds {
	bounds := passedValueBounds{
		calls:     calls,
		adjacency: adjacency,
		sinks:     map[string]bool{},
		exempt:    map[string]bool{},
		reaches:   map[string]bool{},
	}
	for _, sink := range sinks {
		bounds.sinks[sink] = true
	}
	for node := range requiredLayer {
		bounds.exempt[node] = true
	}
	for _, source := range sources {
		bounds.exempt[source] = true
	}
	return bounds
}

func (p *passedValueBounds) reachedFrom(source string, parents map[string]string) {
	for node := range parents {
		for _, call := range p.calls[node] {
			if p.reachesSink(call.Targets) {
				p.note(functionValueCall{path: call.Path, caller: node}, source)
			}
		}
	}
}

// reachesSink is whether any of targets reaches a sink without passing through the required layer. A source is not a
// target of its own call: it is searched as a source, so what it reaches is reported there.
func (p *passedValueBounds) reachesSink(targets []string) bool {
	for _, target := range targets {
		if p.exempt[target] {
			continue
		}
		if p.reach(target) {
			return true
		}
	}
	return false
}

func (p *passedValueBounds) reach(target string) bool {
	if known, ok := p.reaches[target]; ok {
		return known
	}
	seen := map[string]bool{target: true}
	queue := []string{target}
	found := false
	for len(queue) > 0 && !found {
		node := queue[0]
		queue = queue[1:]
		if p.sinks[node] {
			found = true
			break
		}
		for _, next := range p.adjacency[node] {
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	p.reaches[target] = found
	return found
}

func (p *passedValueBounds) note(call functionValueCall, source string) {
	if p.reached == nil {
		p.reached = map[functionValueCall]string{}
	}
	if _, seen := p.reached[call]; !seen {
		p.reached[call] = source
	}
}

// diagnostics are one DiagLayerBypassFunctionValuePassedNotFollowed per call, sorted by position.
func (p *passedValueBounds) diagnostics() []Diagnostic {
	calls := make([]functionValueCall, 0, len(p.reached))
	for call := range p.reached {
		calls = append(calls, call)
	}
	slices.SortFunc(calls, func(a, b functionValueCall) int {
		return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.caller, b.caller))
	})
	diagnostics := make([]Diagnostic, 0, len(calls))
	for _, call := range calls {
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagLayerBypassFunctionValuePassedNotFollowed,
			Path:    call.path,
			Message: fmt.Sprintf("a call that hands a function value to code outside the roots in %s, reached from %s", call.caller, p.reached[call]),
		})
	}
	return diagnostics
}
