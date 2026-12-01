package render

import (
	"context"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

var _ = Describe("the first-screen block names the base side's own cause (#962)", func() {
	const baseSHA = "0123456789abcdef0123456789abcdef01234567"
	const (
		baseHeadline = "project coverage: head complete; base 0123456789ab INCOMPLETE, so lifecycle (new/existing/resolved) is unknown for project findings, exit status unaffected"
		bothHeadline = "  base 0123456789ab is INCOMPLETE too, so lifecycle (new/existing/resolved) is unknown for project findings"
		moreTail     = "and %d more, listed under base_project_coverage in --format json"
	)
	instruction := "  to see why, scan base " + baseSHA + " on its own: check it out (for example `git worktree add --detach <dir> " + baseSHA + "`), then run `coach codesignal --baseline` there"

	diagnostic := func(code string) domain.Diagnostic { return domain.Diagnostic{Code: code, Message: code + " message"} }
	// diff is a diff report built the way coach builds it: from the head's coverage and, when a base side was analyzed,
	// the base's. The lifecycle diagnostic that says which side is incomplete comes from the builder.
	diff := func(head domain.Coverage, base *domain.Coverage) *codesignal.Report {
		builder, err := codesignal.New(codesignal.Options{ProjectEnabled: true})
		Expect(err).NotTo(HaveOccurred())
		report, err := builder.Build(context.Background(), codesignal.Input{
			Scope:               codesignal.Scope{Base: baseSHA, Revision: "abc1234"},
			ProjectBaseAnalyzed: base != nil,
			ProjectCoverage:     &head,
			BaseProjectCoverage: base,
		})
		Expect(err).NotTo(HaveOccurred())
		return report
	}
	// unavailableBase is a diff that expected a base side and could not analyze it, so it has no coverage to carry.
	unavailableBase := func(head domain.Coverage) *codesignal.Report {
		builder, err := codesignal.New(codesignal.Options{ProjectEnabled: true})
		Expect(err).NotTo(HaveOccurred())
		report, err := builder.Build(context.Background(), codesignal.Input{
			Scope:              codesignal.Scope{Base: baseSHA, Revision: "abc1234"},
			ProjectCoverage:    &head,
			BaseProjectChanges: []codesignal.ProjectChange{{}},
		})
		Expect(err).NotTo(HaveOccurred())
		return report
	}
	completeHead := domain.Coverage{Phase: "go_model_build", Complete: true}
	incompleteBase := func(diagnostics ...domain.Diagnostic) *domain.Coverage {
		return &domain.Coverage{Phase: "go_model_build", Complete: false, Diagnostics: diagnostics}
	}
	block := func(report *codesignal.Report) []string {
		var lines []string
		for _, line := range strings.Split(ReportText(report), "\n") {
			switch {
			case strings.HasPrefix(line, "project coverage:"):
				lines = append(lines, line)
			case len(lines) > 0 && strings.HasPrefix(line, "  "):
				lines = append(lines, line)
			case len(lines) > 0:
				return lines
			}
		}
		return lines
	}

	When("only the base is incomplete and the report carries its coverage", func() {
		It("names the base's cause where the instruction to scan the base used to be", func() {
			report := diff(completeHead, incompleteBase(diagnostic("project_base_a")))

			Expect(block(report)).To(Equal([]string{baseHeadline, "  cause: project_base_a: project_base_a message"}))
		})

		It("keeps a message of several lines indented under its cause", func() {
			multiline := domain.Diagnostic{Code: "project_callgraph_build_failed", Message: "go.mod requires Go 1.99\nbut Go 1.27 is installed"}

			Expect(block(diff(completeHead, incompleteBase(multiline)))).To(Equal([]string{
				baseHeadline,
				"  cause: project_callgraph_build_failed: go.mod requires Go 1.99",
				"    but Go 1.27 is installed",
			}))
		})

		It("never names as a cause a call diagnostic that a complete run carries too", func() {
			report := diff(completeHead, incompleteBase(diagnostic("project_call_unresolved_interface"), diagnostic("project_base_a")))

			Expect(block(report)).To(Equal([]string{baseHeadline, "  cause: project_base_a: project_base_a message"}))
		})

		It("names a cause the user can act on before a limit of the analysis", func() {
			report := diff(completeHead, incompleteBase(diagnostic("project_call_unresolved_synthetic_wrapper"), diagnostic("project_base_a")))

			Expect(block(report)[1:]).To(Equal([]string{
				"  cause: project_base_a: project_base_a message",
				"  cause: project_call_unresolved_synthetic_wrapper: project_call_unresolved_synthetic_wrapper message",
			}))
		})

		It("counts a repeated cause once, with its occurrences", func() {
			report := diff(completeHead, incompleteBase(diagnostic("project_base_a"), diagnostic("project_base_a")))

			Expect(block(report)).To(ContainElement("  cause: project_base_a: project_base_a message (2 occurrences)"))
		})

		It("prints the first three causes and says where the rest are listed", func() {
			base := incompleteBase(diagnostic("project_base_a"), diagnostic("project_base_b"), diagnostic("project_base_c"), diagnostic("project_base_d"), diagnostic("project_base_e"))

			lines := block(diff(completeHead, base))

			Expect(lines).To(HaveLen(1 + 3 + 1))
			Expect(lines[len(lines)-1]).To(Equal("  " + strings.Replace(moreTail, "%d", "2", 1)))
		})

		It("prints no count of the rest when the causes are exactly three", func() {
			base := incompleteBase(diagnostic("project_base_a"), diagnostic("project_base_b"), diagnostic("project_base_c"))

			Expect(block(diff(completeHead, base))).To(HaveLen(1 + 3))
		})

		It("does not list the head's diagnostics, which are not the base's", func() {
			head := domain.Coverage{Phase: "go_model_build", Complete: true, Diagnostics: []domain.Diagnostic{diagnostic("project_head_only")}}

			lines := block(diff(head, incompleteBase(diagnostic("project_base_a"))))

			Expect(strings.Join(lines, "\n")).NotTo(ContainSubstring("project_head_only"))
		})
	})

	When("both sides are incomplete, for different reasons", func() {
		head := domain.Coverage{Phase: "go_model_build", Complete: false, Diagnostics: []domain.Diagnostic{diagnostic("project_head_a")}}

		It("names each side's own causes under its own line, and never the other side's", func() {
			report := diff(head, incompleteBase(diagnostic("project_base_a")))

			Expect(block(report)).To(Equal([]string{
				"project coverage: INCOMPLETE; the project results below may be partial",
				"  not evaluated: architecture.layer_bypass, architecture.layer_violation",
				"  cause: project_head_a: project_head_a message",
				bothHeadline,
				"    cause: project_base_a: project_base_a message",
			}))
		})

		It("indents a message of several lines under the base's cause", func() {
			multiline := domain.Diagnostic{Code: "project_base_a", Message: "first line\nsecond line"}

			Expect(block(diff(head, incompleteBase(multiline)))).To(ContainElements(
				"    cause: project_base_a: first line",
				"      second line",
			))
		})

		It("caps the base's causes at three, and says where the rest are listed", func() {
			base := incompleteBase(diagnostic("project_base_a"), diagnostic("project_base_b"), diagnostic("project_base_c"), diagnostic("project_base_d"))

			lines := block(diff(head, base))

			Expect(lines[len(lines)-1]).To(Equal("    " + strings.Replace(moreTail, "%d", "1", 1)))
		})
	})

	When("the base's coverage names no cause that could have made it incomplete", func() {
		// Pin: this holds before the field exists. Only a call diagnostic that a complete run carries too is there, so
		// there is no cause to name and the instruction to scan the base stays.
		It("keeps the instruction to scan the base", func() {
			report := diff(completeHead, incompleteBase(diagnostic("project_call_unresolved_interface")))

			Expect(block(report)).To(Equal([]string{baseHeadline, instruction}))
		})
	})

	When("a report carries a complete coverage for the base", func() {
		// A report coach builds never does, but a decoded one can. A complete coverage has no cause, whatever diagnostics
		// it lists, so the instruction to scan the base stays.
		It("names none of that coverage's diagnostics as a cause", func() {
			report := diff(completeHead, incompleteBase(diagnostic("project_base_a")))
			report.BaseProjectCoverage.Complete = true

			Expect(block(report)).To(Equal([]string{baseHeadline, instruction}))
		})
	})

	When("the base side was expected but unavailable, so the report carries no coverage for it", func() {
		// Pin: this holds before the field exists. With nothing to read there is no cause to name, so the instruction
		// to scan the base stays.
		It("keeps the instruction to scan the base", func() {
			Expect(block(unavailableBase(completeHead))).To(Equal([]string{baseHeadline, instruction}))
		})
	})
})
