package codesignal

import "github.com/lousy-agents/coach/pkg/semantics"

const defaultConstructorDensityRecommendation = "Consolidate overlapping constructor-like functions in this file, or split the file so each constructor's responsibility is clearer."

const constructorDensityWhyItMatters = "A high concentration of constructor-like functions in one file often signals overlapping responsibilities or an object graph that's grown organically rather than by design, making the file harder to navigate and its construction paths harder to reason about."

const constructorDensityEvidence = "constructor-like functions in this file reach the density threshold"

// newConstructorDensitySignal builds the signal for a file's constructor_func findings: one for the file, anchored at
// the first constructor-like function, with every one as a related location. The caller applies the density gate (only
// call this once the file's constructor_func count reaches the threshold) and passes at least one finding; this
// constructor does not re-check the count.
func newConstructorDensitySignal(path string, findings []semantics.Finding) Signal {
	sites := collectDensitySites(path, findings)

	return Signal{
		RuleID:           "structure.constructor_density",
		RuleVersion:      "2",
		Kind:             "constructor_density",
		Category:         "structure",
		Severity:         "low",
		Confidence:       "medium",
		Path:             path,
		Location:         sites.first,
		Evidence:         constructorDensityEvidence,
		MachineEvidence:  densityMachineEvidence("structure.constructor_density", len(findings)),
		RelatedLocations: sites.related,
		WhyItMatters:     constructorDensityWhyItMatters,
		Recommendation:   defaultConstructorDensityRecommendation,
		Provenance: Provenance{
			Producer:    "semantics",
			FindingKind: "constructor_func",
		},
	}
}
