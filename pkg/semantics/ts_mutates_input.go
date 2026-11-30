package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// checkMutatesInputForNode runs the mutates_input detector (Story 2)
// matching n's own kind, when scopes has at least one enclosing
// function-like/method scope to attribute a mutation to.
func (c *tsFeatureCollector) checkMutatesInputForNode(n engine.Node, source []byte, scopes []tsParamScope) {
	if len(scopes) == 0 {
		return
	}
	switch n.Kind() {
	case "assignment_expression", "augmented_assignment_expression":
		c.checkMutatesInputAssignment(n, source, scopes)
	case "unary_expression":
		c.checkMutatesInputDelete(n, source, scopes)
	case "call_expression":
		c.checkMutatesInputCall(n, source, scopes)
	case "update_expression":
		c.checkMutatesInputUpdate(n, source, scopes)
	}
}

// recordMutatesInput resolves base's identifier name against scopes
// (innermost to outermost, so a nested function's own same-named parameter
// shadows an outer one -- D6) and, if it is a tracked identifier-bound
// parameter of some scope, records a deduplicated "mutates_input" Finding
// attributing the mutation at evidence's own source span to that scope's
// owner name. written is the target the mutation assigns to, and nil for a
// mutation that is a call: a write to a member that the parameter's annotation
// declares readonly is not the output of a declared out-parameter.
func (c *tsFeatureCollector) recordMutatesInput(base engine.Node, evidence engine.Node, written engine.Node, source []byte, scopes []tsParamScope) {
	name := base.Utf8Text(source)
	var owner string
	var declaration uint
	var output tsDeclaredOutParameter
	var shape resultShape
	declaredOutput := false
	found := false
	for i := len(scopes) - 1; i >= 0; i-- {
		isParam, ok := scopes[i].bindings[name]
		if !ok {
			continue
		}
		if !isParam {
			return
		}
		owner = scopes[i].ownerName
		declaration = scopes[i].declaration
		output, declaredOutput = scopes[i].outParameters[name]
		shape = scopes[i].result
		found = true
		break
	}
	if !found {
		return
	}

	group := mutatesInputGroup{declaration: declaration, paramName: name}
	c.findings = c.mutatesInput.record(c.findings, group, owner, evidence, shape)
	if declaredOutput {
		c.settleOutParameterFinding(group, output.contradictedBy(written, source))
	}
}

// settleOutParameterFinding gives the finding of group the confidence and advice of a declared out-parameter, unless
// a write through the parameter, this one or an earlier one, contradicts its declared type: such a finding keeps the
// confidence and advice of a hidden mutation, however many other writes it holds.
func (c *tsFeatureCollector) settleOutParameterFinding(group mutatesInputGroup, contradicted bool) {
	if c.contradictedOutputs == nil {
		c.contradictedOutputs = map[mutatesInputGroup]bool{}
	}
	if contradicted {
		c.contradictedOutputs[group] = true
	}
	finding := &c.findings[c.mutatesInput[group]]
	if c.contradictedOutputs[group] {
		*finding = asHiddenMutationFinding(*finding, group.paramName)
		return
	}
	*finding = asDeclaredOutParameterFinding(*finding, group.paramName)
}
