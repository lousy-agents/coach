package codesignal

import "github.com/lousy-agents/coach/pkg/semantics"

const defaultHiddenInputMutationRecommendation = "Return the updated value instead of mutating caller-owned state, or make the in-place behavior explicit through the API name and documentation."

const hiddenInputMutationWhyItMatters = "Mutating a caller-owned input can create behavior that is not visible from the function signature, make outcomes dependent on call ordering, introduce temporal coupling, make tests and local reasoning more difficult, and surprise callers that expect an input to remain unchanged."

func newHiddenInputMutationSignal(path string, finding semantics.Finding) Signal {
	confidence := Confidence("medium")
	switch finding.Confidence {
	case "low", "medium", "high":
		confidence = Confidence(finding.Confidence)
	}

	recommendation := finding.Recommendation
	if recommendation == "" {
		recommendation = defaultHiddenInputMutationRecommendation
	}

	return Signal{
		RuleID:           "state.hidden_input_mutation",
		RuleVersion:      "2",
		Kind:             "hidden_input_mutation",
		Category:         "state_management",
		Severity:         "medium",
		Confidence:       confidence,
		Path:             path,
		Subject:          finding.Name,
		Location:         finding.Location,
		Evidence:         finding.Evidence,
		RelatedLocations: writeSites(path, finding),
		WhyItMatters:     hiddenInputMutationWhyItMatters,
		Recommendation:   recommendation,
		SuggestedSkill:   finding.SuggestedSkill,
		Provenance: Provenance{
			Producer:    "semantics",
			FindingKind: "mutates_input",
		},
	}
}

// writeSites lists every write the finding covers, so that a reader can jump to each. The signal's identity names no
// write, so adding a write to a function that is already reported leaves the signal what it was.
func writeSites(path string, finding semantics.Finding) []ProjectLocation {
	sites := make([]ProjectLocation, 0, len(finding.RelatedLocations))
	for _, location := range finding.RelatedLocations {
		sites = append(sites, ProjectLocation{Path: path, Location: location})
	}
	return sites
}
