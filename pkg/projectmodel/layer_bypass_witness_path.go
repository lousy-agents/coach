package projectmodel

import "cmp"

// layerBypassNodePosition is one local function's resolved declaration
// position. Go classifies a node against the required layer by Dir, because a
// Go layer is a set of package directories (see domain.AnyLayerPrefixContains);
// TypeScript classifies it by File, because a TypeScript layer prefix may name
// a single file (see domain.AnyLayerPrefixContains). File/Line are also the
// repository-relative position LayerBypassStep.Path/Line carry into
// LayerBypassWitness.Path.
type layerBypassNodePosition struct {
	Dir  string
	File string
	Line int
	// Name is the node as a witness shows it, when it differs from the node's identity (a generic instantiation).
	Name string
}

// stepPathFullyClassified reports whether every non-sink node on stepPath
// (i.e. every node but the last) has an entry in nodePositions. A node with
// no entry has an unresolvable package directory (see fnPosition), so its
// required-layer membership was never evaluated; the caller must treat that
// as ambiguous rather than assume the node is outside RequiredLayer.
func stepPathFullyClassified(stepPath []ReachabilityStep, nodePositions map[string]layerBypassNodePosition) bool {
	if len(stepPath) == 0 {
		return true
	}
	for _, step := range stepPath[:len(stepPath)-1] {
		if _, ok := nodePositions[step.NodeID]; !ok {
			return false
		}
	}
	return true
}

// layerBypassSteps converts stepPath (reconstructReachabilityPath's shared
// ReachabilityStep shape) into LayerBypassSteps, filling Path/Line from
// nodePositions for whichever nodes resolved a position -- leaving them
// zero-valued for the rest (typically only the sink).
func layerBypassSteps(stepPath []ReachabilityStep, nodePositions map[string]layerBypassNodePosition) []LayerBypassStep {
	steps := make([]LayerBypassStep, len(stepPath))
	for i, step := range stepPath {
		pos := nodePositions[step.NodeID]
		steps[i] = LayerBypassStep{NodeID: cmp.Or(pos.Name, step.NodeID), Path: pos.File, Line: pos.Line}
	}
	return steps
}
