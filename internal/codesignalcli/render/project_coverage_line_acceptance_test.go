package render

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

var _ = Describe("the first-screen project coverage block (#934)", func() {
	incomplete := func(diagnostics ...domain.Diagnostic) *codesignal.Report {
		return &codesignal.Report{
			Scope:           codesignal.Scope{Baseline: true, Revision: "abc1234"},
			ProjectCoverage: &domain.Coverage{Phase: "go_model_build", Complete: false, Diagnostics: diagnostics},
		}
	}
	diagnostic := func(code string) domain.Diagnostic { return domain.Diagnostic{Code: code, Message: code + " message"} }
	block := func(report *codesignal.Report) []string {
		var lines []string
		for _, line := range strings.Split(ReportText(report), "\n") {
			if strings.HasPrefix(line, "project coverage:") || strings.HasPrefix(line, "  not evaluated:") || strings.HasPrefix(line, "  cause:") || strings.HasPrefix(line, "  and ") {
				lines = append(lines, line)
			}
		}
		return lines
	}

	It("prints the first three causes and counts the rest", func() {
		lines := block(incomplete(diagnostic("project_root_a"), diagnostic("project_root_b"), diagnostic("project_root_c"), diagnostic("project_root_d"), diagnostic("project_root_e")))

		Expect(lines).To(HaveLen(1 + 1 + 3 + 1))
		Expect(lines[len(lines)-1]).To(Equal("  and 2 more, listed under Project coverage below"))
	})

	It("prints no count of the rest when the causes are exactly three", func() {
		lines := block(incomplete(diagnostic("project_root_a"), diagnostic("project_root_b"), diagnostic("project_root_c")))

		Expect(lines).To(HaveLen(1 + 1 + 3))
		Expect(lines).NotTo(ContainElement(HavePrefix("  and ")))
	})

	It("names a cause the user can act on before a limit of the analysis", func() {
		lines := block(incomplete(diagnostic("project_call_unresolved_reflection"), diagnostic("project_root_a")))

		Expect(lines[len(lines)-2:]).To(Equal([]string{"  cause: project_root_a: project_root_a message", "  cause: project_call_unresolved_reflection: project_call_unresolved_reflection message"}))
	})

	It("counts a repeated cause once, with its occurrences", func() {
		lines := block(incomplete(diagnostic("project_root_a"), diagnostic("project_root_a")))

		Expect(lines).To(ContainElement("  cause: project_root_a: project_root_a message (2 occurrences)"))
	})

	DescribeTable("names only the rules the failed phase feeds",
		func(want string, codes ...string) {
			var diagnostics []domain.Diagnostic
			for _, code := range codes {
				diagnostics = append(diagnostics, diagnostic(code))
			}

			Expect(block(incomplete(diagnostics...))).To(ContainElement("  not evaluated: " + want))
		},
		Entry("a call-graph failure", "architecture.layer_bypass", "project_callgraph_build_failed"),
		Entry("a layer-bypass failure", "architecture.layer_bypass", "project_layer_bypass_source_load_failed"),
		Entry("an analysis limit of the call graph", "architecture.layer_bypass", "project_call_unresolved_interface"),
		Entry("two failures of the layer-bypass phases name the rule once", "architecture.layer_bypass", "project_callgraph_build_failed", "project_layer_bypass_source_load_failed"),
		Entry("a root failure", "architecture.layer_bypass, architecture.layer_violation", "project_root_unavailable"),
		Entry("a root failure after a call-graph failure", "architecture.layer_bypass, architecture.layer_violation", "project_callgraph_build_failed", "project_root_unavailable"),
	)

	It("names no unevaluated rule when only the report's own diagnostics say coverage is incomplete", func() {
		report := incomplete()
		report.Diagnostics = []codesignal.Diagnostic{{Kind: codesignal.DiagKindProjectCoverageIncomplete, Message: "project analysis coverage is incomplete"}}

		lines := block(report)

		Expect(lines).To(Equal([]string{
			"project coverage: INCOMPLETE; the project results below may be partial",
			"  cause: project_coverage_incomplete: project analysis coverage is incomplete",
		}))
	})

	It("names the lifecycle cause when the head is complete and the base is not", func() {
		report := incomplete()
		report.ProjectCoverage.Complete = true
		report.Diagnostics = []codesignal.Diagnostic{{Kind: codesignal.DiagKindProjectLifecycleIndeterminate, Message: "base coverage incomplete"}}

		Expect(block(report)).To(ContainElement("  cause: project_lifecycle_indeterminate: base coverage incomplete"))
	})
})
