package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const noPolicyTypeScriptHintLine = "coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config"

// printNoPolicyTypeScriptHint names the next step after a text-report baseline scan that read no project policy in a
// repository with tracked TypeScript sources (.ts, .tsx, .mts or .cts, not their declaration files or sources under node_modules or a dot-prefixed directory, which
// the scan never counts). It is message-only: the report and the exit code are left as they are.
// A JSON report, which the self-review hook reads, never carries it. A policy committed at HEAD and missing on disk is
// already warned about in the report. The step the hint names needs a terminal to answer, so the hint is not printed
// where no one could take it: under --no-interactive, under CI, or with no controlling terminal.
func printNoPolicyTypeScriptHint(dir string, f codesignalFlags, report *codesignal.Report, stderr *os.File) {
	if !f.baseline || f.format != "text" || nonInteractiveRequested(f) || !authoringInteractive(f.noInteractive) || report.Scope.Policy != nil {
		return
	}
	if _, absent := codesignal.DiagnosticOfKind(report.Diagnostics, codesignal.DiagKindProjectPolicyAbsentOnDisk); absent {
		return
	}
	if !trackedTypeScriptSource(dir, report.Scope.Revision) {
		return
	}
	fmt.Fprintln(stderr, noPolicyTypeScriptHintLine)
}

func trackedTypeScriptSource(dir, revision string) bool {
	files, _, err := gitrepo.DiscoverTrackedFiles(dir, revision)
	if err != nil {
		return false
	}
	for _, file := range files {
		if projectmodel.TypeScriptFirstPartySource(".", file.Path) {
			return true
		}
	}
	return false
}
