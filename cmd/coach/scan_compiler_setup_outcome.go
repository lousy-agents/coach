package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

func printNoSetupChoices(stderr *os.File, dir string, wrapped *tssetup.CompilerUnresolvedErrorWithReadiness, result tssetup.CompilerSetupOfferResult) {
	if route := compilerGapRouteLine(wrapped.Readiness, wrapped.Policy, dir); route != "" {
		fmt.Fprintln(stderr, route)
		return
	}
	if tstoolchain.GuidanceOfResult(wrapped.Readiness) == "" {
		for _, line := range withheldSetupChoicesLines(result.Withheld) {
			fmt.Fprintln(stderr, line)
		}
	}
	printUnresolvedGuidance(stderr, wrapped.Readiness, wrapped.Policy, dir)
}

func printSetupNotCompleted(stderr *os.File, dir string, wrapped *tssetup.CompilerUnresolvedErrorWithReadiness, result tssetup.CompilerSetupOfferResult) {
	switch {
	case result.Cancelled:
		fmt.Fprintln(stderr, "coach codesignal: compiler setup was cancelled or not confirmed; no report was produced and no setup command ran.")
	case !result.Succeeded:
		fmt.Fprintf(stderr, "coach codesignal: compiler setup failed (%s); no report was produced.\n", result.FailureDetail)
		if line := setupResidueDisclosure(result); line != "" {
			fmt.Fprintln(stderr, line)
		}
	case result.PostInstallReadiness == nil:
		fmt.Fprintln(stderr, "coach codesignal: compiler setup succeeded, but the readiness recheck itself failed to run; no report was produced.")
	default:
		fmt.Fprintln(stderr, "coach codesignal: compiler setup succeeded, but the readiness recheck still reports a gap; no report was produced.")
	}
	printUnresolvedGuidance(stderr, wrapped.Readiness, wrapped.Policy, dir)
}
