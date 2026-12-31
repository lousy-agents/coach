package render

import (
	"slices"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

func initFindings(verification *policyproposal.Verification) []initFinding {
	findings := []initFinding{}
	if verification == nil {
		return findings
	}
	for _, finding := range verification.Findings {
		findings = append(findings, initFinding(finding))
	}
	return findings
}

func initVerificationOf(verification *policyproposal.Verification) *initVerification {
	if verification == nil {
		return nil
	}
	return &initVerification{Complete: verification.Complete, Causes: append([]string{}, slices.Clone(verification.Causes)...)}
}
