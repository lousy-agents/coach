package semantics_test

import (
	"context"
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

func mutationsOfTypeScript(source string) []semantics.Finding {
	GinkgoHelper()
	result, err := mustAnalyzer().AnalyzeBytes(context.Background(), semantics.FileInput{
		Path:     "example.ts",
		Language: semantics.LanguageTypeScript,
		Content:  []byte(source),
	})
	Expect(err).NotTo(HaveOccurred())
	Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))

	var mutations []semantics.Finding
	for _, finding := range result.Findings {
		if finding.Kind == "mutates_input" {
			mutations = append(mutations, finding)
		}
	}
	return mutations
}

func withBody(statement string) string {
	return fmt.Sprintf("type T = { n: number; items: T[] };\nfunction f(p: T[], q: T, x: T): void {\n  %s\n}\n", statement)
}

var _ = Describe("TypeScript mutation of a parameter through a type assertion (GitHub issue #988)", func() {
	When("a parameter declared readonly is mutated through an assertion that removes the readonly", func() {
		It("reports one medium-confidence finding for the function and its parameter", func() {
			findings := mutationsOfTypeScript(`type Violation = { rule_id: string; message: string };
export function validateFrozen(action: string, violations: readonly Violation[]): void {
  (violations as Violation[]).push({ rule_id: "LP-003", message: action });
}
`)

			Expect(findings).To(HaveLen(1))
			Expect(findings[0].Name).To(Equal("validateFrozen:violations"))
			Expect(findings[0].Confidence).To(Equal("medium"))
		})
	})

	DescribeTable("a mutating call on a parameter wrapped in an assertion is reported as the unwrapped call is",
		func(spelling string) {
			plain := mutationsOfTypeScript(withBody("p.push(x);"))
			Expect(plain).To(HaveLen(1))

			wrapped := mutationsOfTypeScript(withBody(spelling))

			Expect(wrapped).To(HaveLen(1), "one finding for %q", spelling)
			Expect(wrapped[0].Name).To(Equal(plain[0].Name))
			Expect(wrapped[0].Confidence).To(Equal(plain[0].Confidence))
			Expect(wrapped[0].Recommendation).To(Equal(plain[0].Recommendation))
			Expect(wrapped[0].SuggestedSkill).To(Equal(plain[0].SuggestedSkill))
		},
		Entry("as T[]", "(p as T[]).push(x);"),
		Entry("angle-bracket assertion", "(<T[]>p).push(x);"),
		Entry("non-null assertion", "(p!).push(x);"),
		Entry("satisfies", "(p satisfies T[]).push(x);"),
		Entry("as through unknown", "(p as unknown as T[]).push(x);"),
		Entry("assertion inside a non-null chain", "(p as T[])!.push(x);"),
		Entry("assertion inside parentheses", "((p as T[])).push(x);"),
		Entry("a subscripted method name", `(p as T[])["push"](x);`),
	)

	DescribeTable("a write through a parameter wrapped in an assertion is reported as the unwrapped write is",
		func(plainWrite, wrappedWrite string) {
			plain := mutationsOfTypeScript(withBody(plainWrite))
			Expect(plain).To(HaveLen(1))

			wrapped := mutationsOfTypeScript(withBody(wrappedWrite))

			Expect(wrapped).To(HaveLen(1), "one finding for %q", wrappedWrite)
			Expect(wrapped[0].Name).To(Equal(plain[0].Name))
			Expect(wrapped[0].Confidence).To(Equal(plain[0].Confidence))
		},
		Entry("member assignment", "q.n = 1;", "(q as T).n = 1;"),
		Entry("subscript assignment", "p[0] = x;", "(p as T[])[0] = x;"),
		Entry("nested member assignment", "q.items.length = 0;", "(q as T).items.length = 0;"),
		Entry("compound assignment", "q.n += 1;", "(q as T).n += 1;"),
		Entry("increment", "q.n++;", "(q as T).n++;"),
		Entry("delete", "delete q.n;", "delete (q as T).n;"),
		Entry("destructuring target", "[q.n] = [1];", "[(q as T).n] = [1];"),
	)

	DescribeTable("an assertion over something that is not a parameter reports nothing",
		func(statement string) {
			Expect(mutationsOfTypeScript(withBody(statement))).To(BeEmpty())
		},
		Entry("a local", "const local: T[] = []; (local as T[]).push(x);"),
		Entry("a call result", "(g() as T[]).push(x);"),
		Entry("a literal", "([] as T[]).push(x);"),
		Entry("a local that shadows the parameter", "{ const p: T[] = []; (p as T[]).push(x); }"),
		Entry("a write through a local", "const o: T = x; (o as T).n = 1;"),
		Entry("a write through a call result", "(g() as T).n = 1;"),
		Entry("a call that does not mutate", "(p as T[]).slice(0);"),
		Entry("an assertion on the argument, not the receiver", "const local: T[] = []; local.push(p as unknown as T);"),
		Entry("a rebind of the asserted parameter's name", "p = [] as T[];"),
	)
})
