package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

func reportPrepareCompilerMiseResult(result tssetup.PrepareCompilerMiseResult, revision, policyPath string, stderr *os.File) int {
	if result.PolicyRequired {
		for _, line := range policyRequiredLines(prepareCompilerMiseUsagePrefix, result.PolicyCode, result.PolicyRemedy, result.PolicyCause, result.CauseText, revision, policyPath) {
			fmt.Fprintln(stderr, line)
		}
		return 2
	}
	if result.RuntimeGapCode != "" {
		fmt.Fprintf(stderr, "%s: %s is a runtime-boundary gap; Coach has no compiler-setup command for it. Resolve the host Node runtime, then rerun --check-project.\n", prepareCompilerMiseUsagePrefix, result.RuntimeGapCode)
		return 2
	}
	if result.NoChoicesOffered {
		line := "no executable mise compiler-setup choice is currently offered; nothing was set up." + scanRouteSentence(result.ScanRoute)
		if result.CompilerGuidance != "" {
			line += " " + result.CompilerGuidance
		}
		fmt.Fprintf(stderr, "%s: %s\n", prepareCompilerMiseUsagePrefix, line)
		return 2
	}
	if result.Cancelled {
		fmt.Fprintf(stderr, "%s: setup was cancelled or not confirmed; no report was produced and no mise state was changed.\n", prepareCompilerMiseUsagePrefix)
		return 2
	}
	if !result.Trusted {
		fmt.Fprintf(stderr, "%s: the selected mise scope refused (%s); no report was produced.\n", prepareCompilerMiseUsagePrefix, result.Code)
		return 2
	}
	if !result.Succeeded {
		switch {
		case result.VerificationFailed():
			fmt.Fprintf(stderr, "%s: mise install exited 0 but the installed TypeScript %s is not eligible (%s); expected the native platform package %s alongside it -- Coach does not attempt to repair or clean this up.\n", prepareCompilerMiseUsagePrefix, shellword.Display(result.Version), result.Class, tstoolchain.NativeTypescriptPackageName())
		case result.AttemptFailed():
			fmt.Fprintf(stderr, "%s: mise install failed; mise's install store may now contain a partial or failed install of TypeScript %s under the %s scope -- Coach does not attempt to clean this up.\n", prepareCompilerMiseUsagePrefix, shellword.Display(result.Version), result.Choice)
		case result.NeverStarted():
			fmt.Fprintf(stderr, "%s: mise install could not even be started (%s).\n", prepareCompilerMiseUsagePrefix, result.Code)
		default:
			fmt.Fprintf(stderr, "%s: mise install could not even be started.\n", prepareCompilerMiseUsagePrefix)
		}
		return 2
	}

	state, version := "", ""
	if result.PostInstallReadiness != nil {
		state = string(result.PostInstallReadiness.Checks.Compiler.State)
		version = shellword.Display(result.PostInstallReadiness.Checks.Compiler.Version)
	}
	fmt.Fprintf(stderr, "%s: installed TypeScript %s via %s; rerun readiness reports compiler check %s (version=%s).\n", prepareCompilerMiseUsagePrefix, shellword.Display(result.Version), result.Origin, state, version)
	return 0
}

// scanRouteSentence is the second sentence of the nothing-was-set-up message when the project package manager could set
// TypeScript up through the terminal scan; --prepare-compiler itself cannot.
func scanRouteSentence(route string) string {
	if route == "" {
		return ""
	}
	return " To set up with the project package manager, rerun the scan " + route + "."
}
