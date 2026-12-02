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
})
