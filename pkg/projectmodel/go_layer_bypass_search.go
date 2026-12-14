package projectmodel

import "fmt"

// layerBypassSearch is the result of one source/sink witness search.
// truncatedSearch reflects only this search's own budget (MaxSearchNodes, ctx
// wall-time/cancellation), so it alone claims a
// project_layer_bypass_budget_exceeded. layerNotApplied marks the search that
// never ran because the required layer had no node to remove; that cause has its
// own diagnostic and is not a budget. Neither reflects callGraphIncomplete or
// !dirsComplete: both already carry their own diagnostic and already force
// complete to false, and both already force every pair to skip as truncated.
// Folding either into truncatedSearch would additionally claim a
// project_layer_bypass_budget_exceeded that never happened -- e.g. a call-graph
// dead end at an unresolved synthetic wrapper, or a root load failure.
type layerBypassSearch struct {
	witnesses            []LayerBypassWitness
	evaluated            int
	truncatedPairs       int
	nodesVisited         int
	truncatedSearch      bool
	layerNotApplied      bool
	unclassifiedNodeSeen bool
	functionValues       functionValueBounds
	passedValues         passedValueBounds
}

func (s *layerBypassSearch) collectWitnesses(source string, sinks []string, parents map[string]string, nodePositions map[string]layerBypassNodePosition, requiredLayer string, skip bool) {
	for _, sink := range sinks {
		if skip {
			s.truncatedPairs++
			continue
		}
		s.evaluated++
		stepPath, ok := reconstructReachabilityPath(parents, source, sink)
		if !ok {
			continue
		}
		if !stepPathFullyClassified(stepPath, nodePositions) {
			s.unclassifiedNodeSeen = true
			continue
		}
		s.witnesses = append(s.witnesses, LayerBypassWitness{
			ID:               fmt.Sprintf("bypass:%s:%s->%s@%s", requiredLayer, source, sink, LayerBypassAlgorithm),
			Source:           source,
			Sink:             sink,
			RequiredLayer:    requiredLayer,
			Path:             layerBypassSteps(stepPath, nodePositions),
			Confidence:       LayerBypassConfidenceHigh,
			AlgorithmVersion: LayerBypassAlgorithm,
		})
	}
}
