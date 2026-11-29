package render

import (
	"context"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

var _ = Describe("the first-screen block says one cause once (#984)", func() {
	const baseSHA = "0123456789abcdef0123456789abcdef01234567"
	const toolchain = "go.mod requires Go 1.99 or later but the Go toolchain on PATH is 1.27.4: install Go 1.99 or later or put it first on PATH, then re-run"

	incomplete := func(diagnostics ...domain.Diagnostic) *domain.Coverage {
		return &domain.Coverage{Phase: "go_model_build", Complete: false, Diagnostics: diagnostics}
	}
	complete := &domain.Coverage{Phase: "go_model_build", Complete: true}
	// causesOf is the cause lines of the first-screen coverage block, which a reader sees without scrolling.
	causesOf := func(head, base *domain.Coverage) []string {
		builder, err := codesignal.New(codesignal.Options{ProjectEnabled: true})
		Expect(err).NotTo(HaveOccurred())
		report, err := builder.Build(context.Background(), codesignal.Input{
			Scope:               codesignal.Scope{Base: baseSHA, Revision: "abc1234"},
			ProjectBaseAnalyzed: base != nil,
			ProjectCoverage:     head,
			BaseProjectCoverage: base,
		})
		Expect(err).NotTo(HaveOccurred())
		var causes []string
		inBlock := false
		for _, line := range strings.Split(ReportText(report), "\n") {
			inBlock = strings.HasPrefix(line, "project coverage:") || (inBlock && strings.HasPrefix(line, "  "))
			if inBlock && strings.HasPrefix(strings.TrimSpace(line), "cause:") {
				causes = append(causes, line)
			}
		}
		return causes
	}
	diagnostic := func(code, message string) domain.Diagnostic { return domain.Diagnostic{Code: code, Message: message} }

	DescribeTable("the base's causes",
		func(base *domain.Coverage, want ...string) {
			Expect(causesOf(complete, base)).To(Equal(want))
		},
		Entry("two codes with one message are one cause naming both codes",
			incomplete(diagnostic("project_callgraph_build_failed", toolchain), diagnostic("project_layer_bypass_source_load_failed", toolchain)),
			"  cause: project_callgraph_build_failed, project_layer_bypass_source_load_failed: "+toolchain),
		Entry("one code with two messages stays two causes",
			incomplete(diagnostic("project_a", "first message"), diagnostic("project_a", "second message")),
			"  cause: project_a: first message", "  cause: project_a: second message"),
		Entry("the occurrences of the merged codes are counted together",
			incomplete(diagnostic("project_a", "one message"), diagnostic("project_b", "one message"), diagnostic("project_a", "one message")),
			"  cause: project_a, project_b: one message (3 occurrences)"),
		Entry("a raw error the tool captured is left to the JSON report",
			incomplete(diagnostic("project_a", toolchain+"; Coach does not download a toolchain (err: exit status 1: stderr: go: go.mod requires go >= 1.99)")),
			"  cause: project_a: "+toolchain+"; Coach does not download a toolchain"),
		Entry("a raw error that holds a parenthesis of its own, as go's does, is one tail",
			incomplete(diagnostic("project_a", toolchain+"; Coach does not download a toolchain (err: exit status 1: stderr: go: go.mod requires go >= 1.99 (running go 1.27.4; GOTOOLCHAIN=local))")),
			"  cause: project_a: "+toolchain+"; Coach does not download a toolchain"),
		Entry("only the last raw error is the message's tail",
			incomplete(diagnostic("project_a", "failed (err: first) then (err: second)")),
			"  cause: project_a: failed (err: first) then"),
		Entry("a raw error that closes before the message's end is not the message's tail",
			incomplete(diagnostic("project_a", "failed (err: inner) then (again)")),
			"  cause: project_a: failed (err: inner) then (again)"),
		Entry("a parenthesis that does not end the message is not a raw error",
			incomplete(diagnostic("project_a", "failed (err: inner) and then more")),
			"  cause: project_a: failed (err: inner) and then more"),
	)

	It("ranks a group an actionable code reports before a group of limits, though a limit reports it too", func() {
		const limit = "project_call_unresolved_synthetic_wrapper"
		base := incomplete(
			diagnostic(limit, "a limit of the analysis"),
			diagnostic(limit, "a cause the user can act on"),
			diagnostic("project_a", "a cause the user can act on"),
		)

		Expect(causesOf(complete, base)).To(Equal([]string{
			"  cause: " + limit + ", project_a: a cause the user can act on",
			"  cause: " + limit + ": a limit of the analysis",
		}))
	})

	It("says the head's cause once by the same rule", func() {
		head := incomplete(diagnostic("project_a", toolchain+" (err: exit status 1)"), diagnostic("project_b", toolchain+" (err: exit status 1)"))

		Expect(causesOf(head, nil)).To(Equal([]string{"  cause: project_a, project_b: " + toolchain}))
	})
})
