package render

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

var _ = Describe("the first screen names the function-value calls a bounded Go layer-bypass search did not follow (#1208)", func() {
	bounded := func(n int) *codesignal.Report {
		var diagnostics []domain.Diagnostic
		for i := 1; i <= n; i++ {
			diagnostics = append(diagnostics, domain.Diagnostic{
				Code:    domain.DiagLayerBypassFunctionValueNotFollowed,
				Path:    fmt.Sprintf("h.go:%d", i),
				Message: fmt.Sprintf("a call through a function value in app.f%d, reached from app.Handler", i),
			})
		}
		return &codesignal.Report{
			Scope:           codesignal.Scope{Baseline: true, Revision: "abc1234"},
			ProjectCoverage: &domain.Coverage{Phase: "go_model_build", Complete: true, Diagnostics: diagnostics},
		}
	}
	coverageLines := func(report *codesignal.Report) []string {
		var lines []string
		for _, line := range strings.Split(ReportText(report), "\n") {
			if strings.HasPrefix(line, "project coverage:") || (len(lines) > 0 && strings.HasPrefix(line, "  ")) {
				lines = append(lines, line)
			} else if len(lines) > 0 {
				break
			}
		}
		return lines
	}
	notFollowed := func(i int) string {
		return fmt.Sprintf("  not followed: h.go:%d, in app.f%d, reached from app.Handler", i, i)
	}

	It("lists the first three calls and counts the rest", func() {
		Expect(coverageLines(bounded(4))).To(Equal([]string{
			"project coverage: bounded; the project model is complete",
			"  layer bypass: 4 calls through a function value that a handler reaches were not followed, so a bypass through them is not ruled out",
			notFollowed(1), notFollowed(2), notFollowed(3),
			"  and 1 more, listed under Project coverage below",
		}))
	})

	It("lists the calls through a function value ahead of the calls that hand one away, whichever the search found first", func() {
		report := bounded(3)
		passed := domain.Diagnostic{Code: domain.DiagLayerBypassFunctionValuePassedNotFollowed, Path: "p.go:1", Message: "a call that hands a function value to code outside the roots in app.p, reached from app.Handler"}
		report.ProjectCoverage.Diagnostics = append([]domain.Diagnostic{passed}, report.ProjectCoverage.Diagnostics...)

		Expect(coverageLines(report)).To(Equal([]string{
			"project coverage: bounded; the project model is complete",
			"  layer bypass: 3 calls through a function value that a handler reaches were not followed, so a bypass through them is not ruled out",
			"  layer bypass: 1 call that hands a function value to code outside the roots, where the function can reach a sink, was not followed, so a bypass through it is not ruled out",
			notFollowed(1), notFollowed(2), notFollowed(3),
			"  and 1 more, listed under Project coverage below",
		}))
	})

	It("prints no count of the rest when the calls are exactly three", func() {
		Expect(coverageLines(bounded(3))).To(Equal([]string{
			"project coverage: bounded; the project model is complete",
			"  layer bypass: 3 calls through a function value that a handler reaches were not followed, so a bypass through them is not ruled out",
			notFollowed(1), notFollowed(2), notFollowed(3),
		}))
	})

	It("says the head is bounded when only the base of a diff is incomplete", func() {
		report := bounded(1)
		report.Scope = codesignal.Scope{Base: "0123456789abcdef0123456789abcdef01234567", Revision: "abc1234"}
		report.Diagnostics = []codesignal.Diagnostic{{Kind: codesignal.DiagKindProjectLifecycleIndeterminate, Message: "project lifecycle is indeterminate: base coverage incomplete"}}

		lines := coverageLines(report)
		Expect(lines).NotTo(BeEmpty())
		Expect(lines[0]).To(Equal("project coverage: head bounded; base 0123456789ab INCOMPLETE, so lifecycle (new/existing/resolved) is unknown for project findings, exit status unaffected"))
		Expect(lines).To(ContainElement(notFollowed(1)))
	})

	When("the coverage is incomplete for another reason, the bound is not a cause and does not change which rules were evaluated (Key A B1)", func() {
		withCause := func(code string) *codesignal.Report {
			report := bounded(1)
			report.ProjectCoverage.Complete = false
			report.ProjectCoverage.Diagnostics = append(report.ProjectCoverage.Diagnostics, domain.Diagnostic{Code: code, Message: code + " message"})
			return report
		}

		It("names only the other cause on an incomplete head", func() {
			lines := coverageLines(withCause("project_callgraph_build_failed"))

			Expect(lines).To(Equal([]string{
				"project coverage: INCOMPLETE; the project results below may be partial",
				"  not evaluated: architecture.layer_bypass",
				"  cause: project_callgraph_build_failed: project_callgraph_build_failed message",
			}))
		})

		It("keeps a search cut short by its budget partly evaluated", func() {
			lines := coverageLines(withCause("project_layer_bypass_budget_exceeded"))

			Expect(lines).To(ContainElement("  partly evaluated: architecture.layer_bypass"))
			Expect(lines).NotTo(ContainElement(HavePrefix("  not evaluated:")))
			Expect(lines).NotTo(ContainElement(ContainSubstring(domain.DiagLayerBypassFunctionValueNotFollowed)))
		})

		It("names only the other cause among an incomplete base's causes", func() {
			report := bounded(0)
			report.Scope = codesignal.Scope{Base: "0123456789abcdef0123456789abcdef01234567", Revision: "abc1234"}
			report.Diagnostics = []codesignal.Diagnostic{{Kind: codesignal.DiagKindProjectLifecycleIndeterminate, Message: "project lifecycle is indeterminate: base coverage incomplete"}}
			report.BaseProjectCoverage = withCause("project_callgraph_build_failed").ProjectCoverage

			lines := coverageLines(report)
			Expect(lines).To(ContainElement("  cause: project_callgraph_build_failed: project_callgraph_build_failed message"))
			Expect(lines).NotTo(ContainElement(ContainSubstring(domain.DiagLayerBypassFunctionValueNotFollowed)))
		})
	})
})
