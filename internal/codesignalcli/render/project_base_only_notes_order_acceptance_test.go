package render

import (
	"context"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// The first screen's notes are informational and never a cause, so they follow the causes whichever side is incomplete.
// A diff whose base alone is incomplete keeps its headline, the base's causes (or the instruction to scan the base) and
// then the notes about the head's test files.
var _ = Describe("the first-screen block puts the notes after the causes when only the base is incomplete (#1118)", func() {
	const baseSHA = "0123456789abcdef0123456789abcdef01234567"
	const baseHeadline = "project coverage: head complete; base 0123456789ab INCOMPLETE, so lifecycle (new/existing/resolved) is unknown for project findings, exit status unaffected"
	const unlistedNote = "note (this result is unaffected): 2 test files are listed by no tsconfig.json, so --scope all would report coverage incomplete"
	const javaScriptNote = "note (this result is unaffected): 1 JavaScript test file is listed by a tsconfig.json and not analysed, so --scope all would report coverage incomplete"

	headWithNotes := domain.Coverage{
		Phase:    "typescript_model_build",
		Complete: true,
		Diagnostics: []domain.Diagnostic{
			{Code: domain.DiagTestSourcesUnlisted, Message: "test files are unlisted"},
			{Code: domain.DiagTestSourcesListedNotAnalysed, Message: "test files are listed and not analysed"},
		},
		Counts: map[string]int{domain.CountTestSourcesUnlisted: 2, domain.CountTestSourcesListedNotAnalysed: 1},
	}
	firstScreenFrom := func(report *codesignal.Report) []string {
		lines := strings.Split(ReportText(report), "\n")
		for i, line := range lines {
			if line == baseHeadline {
				return lines[i : i+4]
			}
		}
		Fail("no base-only headline in:\n" + ReportText(report))
		return nil
	}
	build := func(base *domain.Coverage) *codesignal.Report {
		builder, err := codesignal.New(codesignal.Options{ProjectEnabled: true})
		Expect(err).NotTo(HaveOccurred())
		head := headWithNotes
		report, err := builder.Build(context.Background(), codesignal.Input{
			Scope:               codesignal.Scope{Base: baseSHA, Revision: "abc1234"},
			ProjectBaseAnalyzed: base != nil,
			ProjectCoverage:     &head,
			BaseProjectCoverage: base,
			BaseProjectChanges:  []codesignal.ProjectChange{{}},
		})
		Expect(err).NotTo(HaveOccurred())
		return report
	}

	It("names the base's cause before both notes", func() {
		base := &domain.Coverage{Phase: "go_model_build", Diagnostics: []domain.Diagnostic{{Code: "project_base_a", Message: "project_base_a message"}}}

		Expect(firstScreenFrom(build(base))).To(Equal([]string{baseHeadline, "  cause: project_base_a: project_base_a message", unlistedNote, javaScriptNote}))
	})

	It("gives the instruction to scan the base before both notes when the base has no cause to name", func() {
		lines := firstScreenFrom(build(nil))

		Expect(lines[1]).To(HavePrefix("  to see why, scan base " + baseSHA))
		Expect(lines[2:]).To(Equal([]string{unlistedNote, javaScriptNote}))
	})
})
