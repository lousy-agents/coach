package codesignal

import "github.com/lousy-agents/coach/pkg/semantics"

const defaultPointerReturnDensityRecommendation = "Reconsider whether all of these functions need to return pointers; returning values where mutation and nil-ness aren't required can simplify ownership and reduce aliasing risk."

const pointerReturnDensityWhyItMatters = "A high concentration of pointer-returning functions in one file can indicate widespread reliance on aliasing and shared mutable state, which makes ownership harder to reason about and increases the risk of unintended mutation through shared references."

const pointerReturnDensityEvidence = "pointer-returning functions in this file reach the density threshold"

// newPointerReturnDensitySignal builds the signal for a file's pointer_return findings: one for the file, anchored at
// the first pointer-returning function, with every one as a related location. The caller applies the density gate
// (only call this once the file's pointer_return count reaches the threshold) and passes at least one finding; this
// constructor does not re-check the count.
func newPointerReturnDensitySignal(path string, findings []semantics.Finding) Signal {
	sites := collectDensitySites(path, findings)

	return Signal{
		RuleID:           "structure.pointer_return_density",
		RuleVersion:      "2",
		Kind:             "pointer_return_density",
		Category:         "structure",
		Severity:         "low",
		Confidence:       "medium",
		Path:             path,
		Location:         sites.first,
		Evidence:         pointerReturnDensityEvidence,
		MachineEvidence:  densityMachineEvidence("structure.pointer_return_density", len(findings)),
		RelatedLocations: sites.related,
		WhyItMatters:     pointerReturnDensityWhyItMatters,
		Recommendation:   defaultPointerReturnDensityRecommendation,
		Provenance: Provenance{
			Producer:    "semantics",
			FindingKind: "pointer_return",
		},
	}
}
