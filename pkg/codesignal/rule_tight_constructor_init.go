package codesignal

import "github.com/lousy-agents/coach/pkg/semantics"

const defaultTightConstructorInitRecommendation = "Inject collaborators through the constructor's parameters or setters instead of instantiating them directly inside it, so tests and callers can substitute alternatives."

const tightConstructorInitWhyItMatters = "A constructor that directly instantiates its own collaborators hardwires those dependencies, making the type harder to test in isolation, harder to substitute alternative implementations for, and more prone to hidden coupling that only surfaces at runtime."

// tightConstructorWorkWhyItMatters is for a finding that lists the calls a constructor makes (the Go form), which
// reads state outside the process rather than instantiating a collaborator.
const tightConstructorWorkWhyItMatters = "A constructor that reads the environment or a file, opens a database or dials a host itself hardwires that state into its type, so a test cannot build the type without it and a caller cannot choose another source."

func newTightCouplingSignal(path string, finding semantics.Finding) Signal {
	whyItMatters := tightConstructorInitWhyItMatters
	if finding.MachineEvidence["calls"] != "" {
		whyItMatters = tightConstructorWorkWhyItMatters
	}

	recommendation := finding.Recommendation
	if recommendation == "" {
		recommendation = defaultTightConstructorInitRecommendation
	}

	return Signal{
		RuleID:           "coupling.tight_constructor_init",
		RuleVersion:      "2",
		Kind:             "tight_constructor_init",
		Category:         "coupling",
		Severity:         "medium",
		Confidence:       "medium",
		Path:             path,
		Subject:          finding.Name,
		Location:         finding.Location,
		Evidence:         finding.Evidence,
		MachineEvidence:  finding.MachineEvidence,
		RelatedLocations: siteLocations(path, finding),
		WhyItMatters:     whyItMatters,
		Recommendation:   recommendation,
		SuggestedSkill:   finding.SuggestedSkill,
		Provenance: Provenance{
			Producer:    "semantics",
			FindingKind: "tight_coupling",
		},
	}
}
