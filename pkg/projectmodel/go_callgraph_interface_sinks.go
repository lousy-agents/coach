package projectmodel

import (
	"go/types"
	"sort"
)

// interfaceSink is an interface method each of whose implementations in the loaded program is a pinned sink, so a call
// to it reaches a sink whichever value is behind it. The call graph names it as a node of its own, and the search
// treats that node as a sink, so a witness never names one implementation as if Coach had chosen it.
type interfaceSink struct {
	node            string
	implementations []string
}

var pinnedSinks = func() map[string]bool {
	sinks := make(map[string]bool, len(ReachabilitySinkPatterns))
	for _, sink := range ReachabilitySinkPatterns {
		sinks[sink] = true
	}
	return sinks
}()

// merge adds what an interface dispatch on method resolved to. One implementation is followed. Several are followed
// only when every one is a pinned sink, as the interface method's own node; otherwise the dispatch is a bound.
func (w *calleeWalk) merge(receiver types.Type, method *types.Func, dispatched resolvedCallees) {
	w.result.unresolved = append(w.result.unresolved, dispatched.unresolved...)
	if !dispatched.bounded && len(dispatched.targets)+len(dispatched.interfaceSinks) <= 1 {
		for _, target := range dispatched.targets {
			w.add(target)
		}
		w.result.interfaceSinks = append(w.result.interfaceSinks, dispatched.interfaceSinks...)
		return
	}
	if implementations, ok := allPinnedSinks(dispatched); ok {
		w.result.interfaceSinks = append(w.result.interfaceSinks, interfaceSink{node: interfaceMethodNode(receiver, method), implementations: implementations})
		return
	}
	w.result.bounded = true
}

func allPinnedSinks(dispatched resolvedCallees) ([]string, bool) {
	if dispatched.bounded || len(dispatched.interfaceSinks) > 0 {
		return nil, false
	}
	implementations := make([]string, 0, len(dispatched.targets))
	for _, target := range dispatched.targets {
		id := graphNodeID(target)
		if !pinnedSinks[id] {
			return nil, false
		}
		implementations = append(implementations, id)
	}
	sort.Strings(implementations)
	return implementations, true
}

func interfaceMethodNode(receiver types.Type, method *types.Func) string {
	return "(" + types.TypeString(receiver, nil) + ")." + method.Name()
}

// interfaceSinkFacts are the call edges from the node from to each interface sink a call reached.
func interfaceSinkFacts(from string, sinks []interfaceSink) []CallFact {
	facts := make([]CallFact, 0, len(sinks))
	for _, sink := range sinks {
		facts = append(facts, CallFact{From: from, To: sink.node})
	}
	return facts
}
