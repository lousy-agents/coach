package initrepo

import (
	"context"
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/codesignalcli/render"
	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/internal/policyproposal"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

// Verify runs a baseline scan's project analysis at HEAD with the policy held in memory. No file is selected, so only
// the project rules report.
func (r *Repository) Verify(language, policyPath string, content []byte) (policyproposal.Verification, error) {
	backend := codesignalcli.NewGoProjectBackend()
	if language == string(projectconfig.LanguageTypeScript) {
		backend = codesignalcli.NewTSProjectBackend()
	}
	report, err := codesignalcli.AnalyzeBaseline(context.Background(), r.root, r.revision, nil, nil, "production", codesignal.Coverage{}, &codesignalcli.ProjectAnalysis{
		Policy:       policyref.Discovered(policyPath),
		Language:     language,
		Config:       content,
		ConfigDigest: projectconfig.Digest(content),
		Backend:      backend,
		TestOnly:     sourcescope.IsTestOnlyPath,
	})
	if err != nil {
		return policyproposal.Verification{}, fmt.Errorf("checking the proposed policy: %w", err)
	}
	causes := render.IncompleteCauses(report)
	return policyproposal.Verification{
		Complete: len(causes) == 0 && !codesignal.RequiredCoverageIncomplete(report),
		Causes:   causes,
		Findings: architectureFindings(report),
	}, nil
}

func architectureFindings(report *codesignal.Report) []policyproposal.Finding {
	var findings []policyproposal.Finding
	for _, change := range report.ProjectChanges {
		if !strings.HasPrefix(change.RuleID, "architecture.") {
			continue
		}
		findings = append(findings, policyproposal.Finding{
			RuleID: change.RuleID,
			Path:   change.PrimaryAnchor.Path,
			Line:   int(change.PrimaryAnchor.Location.StartRow) + 1,
			From:   change.MachineEvidence["layer_from"],
			To:     change.MachineEvidence["layer_to"],
		})
	}
	return findings
}
