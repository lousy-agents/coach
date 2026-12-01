package main

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// unresolvedAppendedLine is the line a scan prints after a compiler gap: the interactive-setup remediation, then the
// unsupported-TypeScript wording when the compiler check carries it. A version mismatch shows the wording in place of its
// remediation; the other gaps keep their remediation and add the wording after it.
func unresolvedAppendedLine(unresolved *tssetup.CompilerUnresolvedErrorWithReadiness, hasControllingTerminal bool, language string) string {
	remediation := tssetup.PrepareCompilerRemediationWithReadiness(unresolved.Code, unresolved.Policy, unresolved.Readiness)
	if remediation == "" {
		remediation = tssetup.ScanSetupOfferRemediation(unresolved.Code, unresolved.Policy, unresolved.Readiness)
	}
	guidance := tstoolchain.GuidanceOfResult(unresolved.Readiness)
	if guidance != "" && unresolved.Readiness.Checks.Compiler.Code == projectreadiness.GapTypescriptVersionMismatch {
		remediation, guidance = guidance, ""
	}
	return joinNonEmptyLines(tssetup.AppendedRemediationLine(hasControllingTerminal, language, remediation), guidance)
}

// joinNonEmptyLines is the two lines, with an empty one skipped.
func joinNonEmptyLines(first, second string) string {
	switch {
	case second == "":
		return first
	case first == "":
		return second
	default:
		return first + "\n" + second
	}
}
