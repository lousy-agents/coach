package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// newMutatesInputFinding builds a "mutates_input" Finding (Story 1/3) for a
// mutation of parameter paramName within function/method funcName, located
// at evidence's own source span so tooling can point directly at the
// mutating expression rather than the enclosing declaration.
func newMutatesInputFinding(funcName, paramName string, evidence engine.Node, source []byte) Finding {
	return Finding{
		Kind:           "mutates_input",
		Name:           funcName + ":" + paramName,
		Location:       locationFromNode(evidence),
		Confidence:     "medium",
		Evidence:       evidence.Utf8Text(source),
		Recommendation: "Return a copy instead of mutating the caller's value, or document/rename this function to make the in-place mutation explicit.",
		SuggestedSkill: "refactor-hidden-mutation",
	}
}

// asDeclaredOutParameterFinding lowers finding's confidence and replaces its
// advice for a mutation of a declared out-parameter of a void function: the
// caller cannot be told to return a value the function's own signature
// forbids it to return, and the signature already says the parameter is an
// output. It is still reported; only how sure the finding is, and what it
// suggests, change.
func asDeclaredOutParameterFinding(finding Finding) Finding {
	finding.Confidence = "low"
	finding.Recommendation = "This parameter is a declared out-parameter: the function returns void, so the caller reads its result through the parameter. If that is intended, mark the parameters the function only reads as readonly so the contract is machine-checkable."
	return finding
}
