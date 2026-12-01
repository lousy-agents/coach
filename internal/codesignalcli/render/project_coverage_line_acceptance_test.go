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
			if strings.HasPrefix(line, "project coverage:") || strings.HasPrefix(line, "  not evaluated:") || strings.HasPrefix(line, "  cause:") || strings.HasPrefix(line, "  and ") || strings.HasPrefix(line, "  partly evaluated:") || strings.HasPrefix(line, "  base ") || strings.HasPrefix(line, "  to see why") || strings.HasPrefix(line, "    ") {
				lines = append(lines, line)
			}
		}
		return lines
	}

	const baseSHA = "0123456789abcdef0123456789abcdef01234567"
	baseIncompleteDiagnostic := codesignal.Diagnostic{Kind: codesignal.DiagKindProjectLifecycleIndeterminate, Message: "project lifecycle is indeterminate: base coverage incomplete"}
	baseHeadline := "project coverage: head complete; base 0123456789ab INCOMPLETE, so lifecycle (new/existing/resolved) is unknown for project findings, exit status unaffected"
	baseRemedy := "  to see why, scan base " + baseSHA + " on its own: check it out (for example `git worktree add --detach <dir> " + baseSHA + "`), then run `coach codesignal --baseline` there"
	diff := func(report *codesignal.Report, diagnostics ...codesignal.Diagnostic) *codesignal.Report {
		report.Scope = codesignal.Scope{Base: baseSHA, Revision: "abc1234"}
		report.Diagnostics = diagnostics
		return report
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
		lines := block(incomplete(diagnostic("project_call_unresolved_synthetic_wrapper"), diagnostic("project_root_a")))

		Expect(lines[len(lines)-2:]).To(Equal([]string{"  cause: project_root_a: project_root_a message", "  cause: project_call_unresolved_synthetic_wrapper: project_call_unresolved_synthetic_wrapper message"}))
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
		Entry("an analysis limit of the call graph that makes it incomplete", "architecture.layer_bypass", "project_call_unresolved_synthetic_wrapper"),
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

	It("names the base alone when the head is complete and carries a routine diagnostic (Key B)", func() {
		report := incomplete(diagnostic("project_call_unresolved_framework_registration"))
		report.ProjectCoverage.Complete = true

		Expect(block(diff(report, baseIncompleteDiagnostic))).To(Equal([]string{baseHeadline, baseRemedy}))
	})

	It("names the base alone when the head is complete and carries any other diagnostic (Key B)", func() {
		report := incomplete(diagnostic("project_root_duplicate"))
		report.ProjectCoverage.Complete = true

		Expect(block(diff(report, baseIncompleteDiagnostic))).To(Equal([]string{baseHeadline, baseRemedy}))
	})

	It("names the base too, apart from the head's causes, when both sides are incomplete", func() {
		report := incomplete(diagnostic("project_root_unavailable"))
		lifecycle := codesignal.Diagnostic{Kind: codesignal.DiagKindProjectLifecycleIndeterminate, Message: "project lifecycle is indeterminate: head coverage incomplete; base coverage incomplete"}

		Expect(block(diff(report, lifecycle))).To(Equal([]string{
			"project coverage: INCOMPLETE; the project results below may be partial",
			"  not evaluated: architecture.layer_bypass, architecture.layer_violation",
			"  cause: project_root_unavailable: project_root_unavailable message",
			"  base 0123456789ab is INCOMPLETE too, so lifecycle (new/existing/resolved) is unknown for project findings",
			baseRemedy,
		}))
	})

	It("says nothing of the base when only the head is incomplete", func() {
		report := incomplete(diagnostic("project_root_unavailable"))
		lifecycle := codesignal.Diagnostic{Kind: codesignal.DiagKindProjectLifecycleIndeterminate, Message: "project lifecycle is indeterminate: head coverage incomplete"}

		Expect(block(diff(report, lifecycle))).NotTo(ContainElement(ContainSubstring("base ")))
	})

	It("names no base when the report carries no base revision", func() {
		report := incomplete(diagnostic("project_root_unavailable"))
		report.ProjectCoverage.Complete = true
		withoutBase := diff(report, baseIncompleteDiagnostic)
		withoutBase.Scope.Base = ""

		Expect(block(withoutBase)).NotTo(ContainElement(ContainSubstring("base ")))
	})

	It("names a base whose coverage is unavailable like an incomplete one", func() {
		report := incomplete()
		report.ProjectCoverage.Complete = true
		unavailable := codesignal.Diagnostic{Kind: codesignal.DiagKindProjectLifecycleIndeterminate, Message: "project lifecycle is indeterminate: base coverage unavailable"}

		Expect(block(diff(report, unavailable))).To(Equal([]string{baseHeadline, baseRemedy}))
	})

	It("separates the rules a budget stopped part way from those a failure left unevaluated", func() {
		lines := block(incomplete(diagnostic("project_file_budget_exceeded"), diagnostic("project_callgraph_build_failed")))

		Expect(lines).To(ContainElements(
			"  not evaluated: architecture.layer_bypass",
			"  partly evaluated: architecture.layer_violation",
		))
	})

	DescribeTable("a cause that stops a walk part way leaves the rules partly evaluated",
		func(code, rules string) {
			Expect(block(incomplete(diagnostic(code)))).To(ContainElement("  partly evaluated: " + rules))
		},
		Entry("the file budget", "project_file_budget_exceeded", "architecture.layer_bypass, architecture.layer_violation"),
		Entry("a Go discovery that stopped", "project_root_incomplete", "architecture.layer_bypass, architecture.layer_violation"),
		Entry("a TypeScript discovery that stopped", "ts_project_root_incomplete", "architecture.layer_bypass, architecture.layer_violation"),
		Entry("a TypeScript root whose scope is incomplete", "project_root_scope_incomplete", "architecture.layer_bypass, architecture.layer_violation"),
		Entry("the call-graph budget", "project_callgraph_budget_exceeded", "architecture.layer_bypass"),
		Entry("the layer-bypass budget", "project_layer_bypass_budget_exceeded", "architecture.layer_bypass"),
		Entry("the reachability budget", "project_reachability_budget_exceeded", "architecture.layer_bypass"),
	)

	DescribeTable("a cause that leaves a rule without its input is not evaluated, not partly",
		func(code, rules string) {
			Expect(block(incomplete(diagnostic(code)))).To(ContainElement("  not evaluated: " + rules))
		},
		Entry("a root that is unavailable", "project_root_unavailable", "architecture.layer_bypass, architecture.layer_violation"),
		Entry("no source in the roots", "project_roots_empty", "architecture.layer_bypass, architecture.layer_violation"),
		Entry("a backend that is unavailable", "project_backend_unavailable", "architecture.layer_bypass, architecture.layer_violation"),
		Entry("a failed call-graph build", "project_callgraph_build_failed", "architecture.layer_bypass"),
		Entry("a layer-bypass source that did not load", "project_layer_bypass_source_load_failed", "architecture.layer_bypass"),
	)

	It("names a rule partly evaluated alone when a budget is the only cause", func() {
		lines := block(incomplete(diagnostic("project_root_incomplete")))

		Expect(lines).To(ContainElement("  partly evaluated: architecture.layer_bypass, architecture.layer_violation"))
		Expect(lines).NotTo(ContainElement(HavePrefix("  not evaluated:")))
	})

	It("indents the continuation lines of a cause under it", func() {
		multiline := domain.Diagnostic{Code: "project_callgraph_build_failed", Message: "-: # example.com/app/pkg/service\npkg/service/service.go:3:19: undefined: undefinedThing"}

		lines := block(incomplete(multiline))

		Expect(lines).To(ContainElements(
			"  cause: project_callgraph_build_failed: -: # example.com/app/pkg/service",
			"    pkg/service/service.go:3:19: undefined: undefinedThing",
		))
	})

	DescribeTable("never prints as a cause a diagnostic that also occurs on a complete run, or one that says the result is unaffected (Key B)",
		func(routine string) {
			lines := block(incomplete(diagnostic(routine), diagnostic("project_root_unavailable")))

			Expect(lines).To(Equal([]string{
				"project coverage: INCOMPLETE; the project results below may be partial",
				"  not evaluated: architecture.layer_bypass, architecture.layer_violation",
				"  cause: project_root_unavailable: project_root_unavailable message",
			}))
		},
		Entry("an interface call", "project_call_unresolved_interface"),
		Entry("a function value call", "project_call_unresolved_function_value"),
		Entry("a reflection call", "project_call_unresolved_reflection"),
		Entry("a handler registration", "project_call_unresolved_framework_registration"),
		Entry("the note about unlisted test files the production scope left out", "project_test_sources_unlisted"),
		Entry("the note about listed JavaScript test files the production scope left out", "project_test_sources_listed_not_analysed"),
	)

	It("names a synthetic wrapper, which makes the call graph incomplete, as a cause", func() {
		lines := block(incomplete(diagnostic("project_call_unresolved_synthetic_wrapper")))

		Expect(lines).To(ContainElement("  cause: project_call_unresolved_synthetic_wrapper: project_call_unresolved_synthetic_wrapper message"))
		Expect(lines).To(ContainElement("  not evaluated: architecture.layer_bypass"))
	})

})
