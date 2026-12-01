package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

const noPolicyTypeScriptHintLine = "coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config"

// printNoPolicyTypeScriptHint names the next step after a text-report baseline scan that read no project policy in a
// repository with tracked .ts or .tsx sources. It is message-only: the report and the exit code are left as they are.
// A JSON report, which the self-review hook reads, never carries it.
func printNoPolicyTypeScriptHint(dir string, textBaseline bool, report *codesignal.Report, stderr *os.File) {
	if !textBaseline || report.Scope.Policy != nil || !trackedTypeScriptSource(dir, report.Scope.Revision) {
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
		if strings.HasSuffix(file.Path, ".ts") || strings.HasSuffix(file.Path, ".tsx") {
			return true
		}
	}
	return false
}
