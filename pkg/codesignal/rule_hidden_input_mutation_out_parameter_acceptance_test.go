package codesignal_test

import (
	"context"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/semantics"
)

var _ = Describe("state.hidden_input_mutation on a declared out-parameter of a void TypeScript function (GitHub issue #268)", func() {
	const source = `function collect(out: string[]): void { out.push("a"); }
function collectAndReturn(out: string[]): string[] { out.push("a"); return out; }
`

	It("carries the analyzer's lower confidence and its advice into the signal, and keeps today's for the function that returns a value", func() {
		analyzer, err := semantics.NewAnalyzer(semantics.AnalyzerOptions{})
		Expect(err).NotTo(HaveOccurred())
		result, err := analyzer.AnalyzeBytes(context.Background(), semantics.FileInput{
			Path: "src/collect.ts", Language: semantics.LanguageTypeScript, Content: []byte(source),
		})
		Expect(err).NotTo(HaveOccurred())

		report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
			Path: "src/collect.ts", Status: "modified", Head: result,
		}}})

		bySubject := map[string]codesignal.Signal{}
		for _, signal := range report.Signals {
			if signal.RuleID == "state.hidden_input_mutation" {
				bySubject[signal.Subject] = signal
			}
		}
		Expect(bySubject).To(HaveLen(2), "both mutations are still reported")
		outParameter, returned := bySubject["collect:out"], bySubject["collectAndReturn:out"]

		Expect(returned.Confidence).To(Equal(codesignal.Confidence("medium")))
		Expect(returned.Recommendation).To(HavePrefix("This returns a result and also changes out"))
		Expect(returned.Recommendation).To(ContainSubstring("temporal coupling"))

		Expect(outParameter.Confidence).To(Equal(codesignal.Confidence("low")), "the analyzer's lower confidence is not dropped on the way to the signal")
		Expect(outParameter.Recommendation).To(ContainSubstring("declares out as its output"))
		Expect(outParameter.Recommendation).To(ContainSubstring("temporal coupling"))
		Expect(regexp.MustCompile(`(?i)\breturn\b`).MatchString(outParameter.Recommendation)).To(BeFalse(), "got %q", outParameter.Recommendation)
		Expect(outParameter.Severity).To(Equal(returned.Severity), "severity is not changed by this rule's confidence")
	})
})
