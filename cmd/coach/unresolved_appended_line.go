package main

import (
	"fmt"
	"io"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"
)

// unresolvedAppendedLine is the line a scan prints after a compiler gap: the interactive-setup remediation, then the
// unsupported-TypeScript wording when the compiler check carries it. A version mismatch shows the wording in place of its
// remediation; the other gaps keep their remediation and add the wording after it.
func unresolvedAppendedLine(unresolved *tssetup.CompilerUnresolvedErrorWithReadiness, hasControllingTerminal bool, language, dir string) string {
	remediation := tssetup.PrepareCompilerRemediationWithReadiness(unresolved.Code, unresolved.Policy, unresolved.Readiness)
	if remediation == "" {
		remediation = scanSetupRemediation(unresolved, dir)
	}
	guidance := scanGuidance(unresolved.Readiness, unresolved.Policy, dir)
	if route := compilerGapRouteLine(unresolved.Readiness, unresolved.Policy, dir); route != "" && (guidance != "" || remediation == "") {
		return route
	}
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

// printUnresolvedGuidance prints the unsupported-TypeScript wording a compiler gap carries, after its remediation line. A
// terminal scan prints it as a non-terminal scan does, so the wording reaches the user either way.
func printUnresolvedGuidance(stderr io.Writer, readiness *projectreadiness.Result, policy policyref.Ref, dir string) {
	if guidance := scanGuidance(readiness, policy, dir); guidance != "" {
		fmt.Fprintln(stderr, guidance)
	}
}
