package render

import (
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// The text report prints values a repository controls: its package.json, its policy's roots and layers, its file names,
// and what its source says. Each such value reaches the terminal escaped, and a free-text value cannot start a line of
// Coach's own, so a repository escape sequence never reaches the terminal.
var _ = Describe("the text report escapes a repository value it prints (#1115)", func() {
	const hostile = "apps\n\x1b[2Jx"
	quoted := strconv.Quote(hostile)
	escaped := quoted[1 : len(quoted)-1]

	expectEscaped := func(out string) {
		GinkgoHelper()
		Expect(out).NotTo(ContainSubstring("\x1b"), "a raw escape reaches the report: %q", out)
		Expect(out).NotTo(ContainSubstring("apps\n\x1b"), "the value's newline reaches the report unescaped: %q", out)
		Expect(out).To(ContainSubstring(escaped), "the value is shown in Go syntax: %q", out)
	}

	It("shows a selected root escaped in the provenance section", func() {
		report := &codesignal.Report{ProjectProvenance: &codesignal.ProjectProvenance{Language: "typescript", SelectedRoots: []string{"apps", hostile}}}

		expectEscaped(ReportText(report))
	})

	It("shows a package-manager version escaped in the provenance section", func() {
		report := &codesignal.Report{ProjectProvenance: &codesignal.ProjectProvenance{
			Language:       "typescript",
			PackageManager: &codesignal.ProvenancePackageManager{Kind: "npm", Version: hostile, Origin: "package_json"},
		}}

		expectEscaped(ReportText(report))
	})

	It("shows a policy root escaped in the project scope section", func() {
		report := &codesignal.Report{ProjectScope: &codesignal.ProjectScopeReport{
			Head: codesignal.ProjectScopeRevisionReport{Roots: []domain.ProjectScopeRoot{{Root: hostile}}},
		}}

		expectEscaped(ReportText(report))
	})

	It("shows a layer escaped in the project scope section", func() {
		report := &codesignal.Report{ProjectScope: &codesignal.ProjectScopeReport{
			Head: codesignal.ProjectScopeRevisionReport{MatchedLayers: []string{hostile}},
		}}

		expectEscaped(ReportText(report))
	})

	It("shows a configuration file name escaped in the worktree line", func() {
		report := &codesignal.Report{Scope: codesignal.Scope{Worktree: &codesignal.WorktreeScope{ConfigFiles: []string{hostile}}}}

		expectEscaped(ReportText(report))
	})

	It("shows a signal path escaped", func() {
		report := &codesignal.Report{Signals: []codesignal.Signal{{RuleID: "r", Severity: "medium", Path: hostile}}}

		expectEscaped(ReportText(report))
	})

	It("shows a diagnostic path escaped", func() {
		report := &codesignal.Report{Diagnostics: []codesignal.Diagnostic{{Kind: "k", Path: hostile, Message: "m"}}}

		expectEscaped(ReportText(report))
	})

	It("shows a project change path escaped", func() {
		report := &codesignal.Report{ProjectChanges: []codesignal.ProjectChange{{SemanticKey: "k", PrimaryAnchor: codesignal.ProjectLocation{Path: hostile}}}}

		expectEscaped(ReportText(report))
	})

	It("lays a newline in free text out as an indented continuation, and escapes a carriage return, an escape and a NEL", func() {
		forged := "apps\n\rFORGED\x1b[2Jx\u0085y"
		report := &codesignal.Report{Signals: []codesignal.Signal{{RuleID: "r", Severity: "medium", Evidence: forged}}}

		out := ReportText(report)

		Expect(strings.ContainsAny(out, "\r\x1b\u0085")).To(BeFalse(), "a raw carriage return, escape or NEL reaches the report: %q", out)
		lines := strings.Split(out, "\n")
		forgedLine := -1
		for i, line := range lines {
			if strings.Contains(line, "FORGED") {
				forgedLine = i
				break
			}
		}
		Expect(forgedLine).To(BeNumerically(">=", 0), "the continuation is printed: %q", out)
		Expect(lines[forgedLine]).To(HavePrefix("  "), "a repository continuation starts indented, never at a report line's column: %q", out)
	})

	It("shows a machine-evidence layer name escaped in full, newline included", func() {
		report := &codesignal.Report{Signals: []codesignal.Signal{{RuleID: "r", Severity: "medium", MachineEvidence: map[string]string{"layer_from": hostile}}}}

		expectEscaped(ReportText(report))
	})
})
