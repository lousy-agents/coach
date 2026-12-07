package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/domain"
)

// Every coach run in this suite that carries --fail-on-incomplete-coverage is cross-checked here, so the strict exemption
// cannot widen by a row's label alone: a run that exits 0 while its report reads incomplete shall have the exempt cause and
// nothing else behind the incompleteness, and the text report prints the note line exactly then. The oracle names the other
// bypass causes itself and does not ask the code under test for them.

const strictExemptionNote = "the strict flag did not fail on unread route handlers in this release"

// routeFrameworkTypesPrefixes open the message of the framework-types cause for a route framework, the other exempt cause. The
// same cause for a data-layer package such as @prisma/client is not exempt, so the oracle reads the package from the message.
var routeFrameworkTypesPrefixes = []string{"types for express were not available", "types for fastify were not available"}

func isExemptBypassCause(d domain.Diagnostic) bool {
	return d.Code == domain.TSGapUnresolvedHandler || d.Code == domain.TSGapStandardLibrary ||
		(d.Code == domain.DiagTSFrameworkTypesUnavailable && slices.ContainsFunc(routeFrameworkTypesPrefixes, func(prefix string) bool { return strings.HasPrefix(d.Message, prefix) }))
}

func isOtherBypassCause(d domain.Diagnostic) bool {
	return slices.Contains(otherBypassIncompletenessCodes, d.Code) || (d.Code == domain.DiagTSFrameworkTypesUnavailable && !isExemptBypassCause(d))
}

// otherBypassIncompletenessCodes are the diagnostic codes that make the bypass phase incomplete besides the exempt causes.
var otherBypassIncompletenessCodes = []string{
	domain.TSGapDynamicImport,
	domain.TSGapUntracedRouteReceiver,
	domain.TSGapUnreadRoutePath,
	domain.TSGapUnmatchedSinkCall,
	domain.DiagLayerBypassBudgetExceeded,
	domain.DiagLayerBypassAmbiguousLayer,
	domain.DiagLayerBypassRequiredLayerUnmatched,
}

type strictOracleReport struct {
	ProjectCoverage *struct {
		Complete    bool                `json:"complete"`
		Diagnostics []domain.Diagnostic `json:"diagnostics"`
	} `json:"project_coverage"`
	ProjectProvenance *struct {
		Head struct {
			Coverage struct {
				Model              string `json:"model"`
				Bypass             string `json:"bypass"`
				BypassStrictExempt bool   `json:"bypass_strict_exempt"`
			} `json:"coverage"`
		} `json:"head"`
	} `json:"project_provenance"`
}

func checkStrictExemption(binary, workingDir string, env []string, args []string, stdout []byte, exitCode int) {
	if !isCodesignalStrictRun(args) || (exitCode != 0 && exitCode != 3) {
		return
	}
	jsonOut, _, _ := runCoachBinaryUnchecked(binary, workingDir, env, jsonRerunArgs(args)...)
	var report strictOracleReport
	if json.Unmarshal(jsonOut, &report) != nil || report.ProjectProvenance == nil || report.ProjectCoverage == nil {
		return
	}
	head := report.ProjectProvenance.Head.Coverage
	exemptCause := slices.ContainsFunc(report.ProjectCoverage.Diagnostics, isExemptBypassCause)
	otherCause := slices.ContainsFunc(report.ProjectCoverage.Diagnostics, isOtherBypassCause)
	incomplete := head.Model == "incomplete" || head.Bypass == "incomplete"
	example := fmt.Sprintf("%v in %s", args, workingDir)

	if exitCode == 3 && exemptCause && otherCause && head.Model == "complete" {
		strictExemptionRuns.record(false, true, example)
	}
	exemptAtZero := exitCode == 0 && incomplete
	if exemptAtZero {
		ExpectWithOffset(2, head.Model).To(Equal("complete"), "exit 0 under the strict flag with an incomplete model: %s", example)
		ExpectWithOffset(2, head.Bypass).To(Equal("incomplete"), "exit 0 under the strict flag with an incomplete report whose bypass phase is not the incomplete one: %s", example)
		ExpectWithOffset(2, head.BypassStrictExempt).To(BeTrue(), "exit 0 under the strict flag without the exemption marked: %s", example)
		ExpectWithOffset(2, exemptCause).To(BeTrue(), "exit 0 under the strict flag with an incomplete report that holds no exempt cause: %s", example)
		ExpectWithOffset(2, otherCause).To(BeFalse(), "exit 0 under the strict flag with another incompleteness cause beside the exempt one: %s", example)
	}
	if outputFormat(args) == "text" {
		printed := strings.Contains(string(stdout), strictExemptionNote)
		ExpectWithOffset(2, printed).To(Equal(exemptAtZero), "the strict note prints exactly when the run exits 0 on an incomplete report (exit %d, incomplete %v): %s", exitCode, incomplete, example)
	}
	strictExemptionRuns.record(exemptAtZero, false, example)
}
