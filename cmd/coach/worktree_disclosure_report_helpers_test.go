package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

func diagnosticKinds(stdout []byte, format string) []string {
	if format == "json" {
		report := decodeCoachReport(stdout)
		kinds := make([]string, len(report.Diagnostics))
		for i, diagnostic := range report.Diagnostics {
			kinds[i] = diagnostic.Kind
		}
		return kinds
	}
	var kinds []string
	for _, line := range strings.Split(string(stdout), "\n") {
		_, rest, ok := strings.Cut(line, "kind: ")
		if !ok {
			continue
		}
		kind, _, _ := strings.Cut(rest, ",")
		kinds = append(kinds, strings.TrimSpace(kind))
	}
	return kinds
}

func countKind(kinds []string, kind string) int {
	n := 0
	for _, got := range kinds {
		if got == kind {
			n++
		}
	}
	return n
}

// worktreeDisclosureBody is the diagnostic text whose kind is
// worktree_changes_not_analyzed. Callers assert the disclosure contract
// against this body so a file name that appears only as an analyzed signal
// does not satisfy it.
func worktreeDisclosureBody(stdout []byte, format string) string {
	if format == "json" {
		return reportWorktreeDisclosureBody(decodeCoachReport(stdout))
	}
	var b strings.Builder
	for _, line := range strings.Split(string(stdout), "\n") {
		if strings.Contains(line, codesignal.DiagKindWorktreeChangesNotAnalyzed) {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func expectedCleanBaselineText(revision string, tracked, analyzed int) string {
	return fmt.Sprintf("coach dev\nRepository Baseline for revision %s (not a diff comparison)\ntracked files discovered: %d, analyzed: %d, unsupported: 0, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0\nNo active CodeSignal findings.\n", revision, tracked, analyzed)
}

func expectedCleanDiffText(revision, base, ref string, filesAnalyzed int) string {
	return fmt.Sprintf("coach dev\nscope: production, filtered: 0, files analyzed: %d, active signals: 0, diagnostics: 0\ncomparing merge base %s of %s with %s\nNo active CodeSignal findings.\n", filesAnalyzed, base, ref, revision)
}

func expectedCleanBaselineJSON(revision string) string {
	return fmt.Sprintf("{\"schema_version\":\"1\",\"scope\":{\"revision\":%q,\"applied_scope\":\"production\",\"baseline\":true,\"tool_version\":\"dev\",\"policy\":null,\"project_language\":null},\"summary\":{\"files_analyzed\":1,\"files_with_diagnostics\":0,\"active_signals\":0,\"introduced_signals\":0,\"existing_signals\":0,\"resolved_signals\":0,\"baseline_signals\":0,\"unknown_signals\":0},\"signals\":[],\"diagnostics\":[],\"coverage\":{\"tracked_files_discovered\":1,\"files_analyzed\":1,\"files_unanalyzable\":0,\"unsupported\":[],\"excluded\":[]},\"incomplete_causes\":[]}\n", revision)
}

func expectedCleanBaseJSON(revision, base, ref string) string {
	return fmt.Sprintf("{\"schema_version\":\"1\",\"scope\":{\"revision\":%q,\"base\":%q,\"base_ref\":%q,\"applied_scope\":\"production\",\"tool_version\":\"dev\",\"policy\":null,\"project_language\":null},\"summary\":{\"files_analyzed\":1,\"files_with_diagnostics\":0,\"active_signals\":0,\"introduced_signals\":0,\"existing_signals\":0,\"resolved_signals\":0,\"baseline_signals\":0,\"unknown_signals\":0},\"signals\":[],\"diagnostics\":[],\"coverage\":{\"unsupported\":[],\"excluded\":[]},\"incomplete_causes\":[]}\n", revision, base, ref)
}

func hasWord(text, word string) bool {
	return regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(word) + `\b`).MatchString(text)
}

func reportWorktreeDisclosureBody(report *codesignal.Report) string {
	var b strings.Builder
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Kind == codesignal.DiagKindWorktreeChangesNotAnalyzed {
			fmt.Fprintf(&b, "%s %s\n", diagnostic.Path, diagnostic.Message)
		}
	}
	return b.String()
}
