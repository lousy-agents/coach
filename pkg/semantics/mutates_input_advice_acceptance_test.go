package semantics_test

import (
	"context"
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// GitHub issue #1066, from the owner's ruling on #983: "The goal is to discourage temporal coupling", and the advice
// "should name temporal coupling". The advice of a mutates_input finding is chosen by what the function that holds the
// write returns; confidence, evidence and name do not change, so no fingerprint moves. The expected texts come from the
// issue, not from Coach's output.
func adviceWhenTheWriteIsTheOnlyEffect(param string) string {
	return fmt.Sprintf("Callers that read %s after this call depend on it having run first, and nothing in the signature says so. That is temporal coupling. Return the new value instead, unless filling %s is this function's documented contract.", param, param)
}

func adviceWhenTheFunctionAlsoReturnsAValue(param string) string {
	return fmt.Sprintf("This returns a result and also changes %s, so a caller who uses only the result misses the change. That is temporal coupling. Return the change too, or split the function, unless filling %s is the documented contract.", param, param)
}

func adviceWhenTheReturnTypeIsNotDeclared(param string) string {
	return fmt.Sprintf("Callers that read %s after this call depend on it having run first, and nothing in the code says so. That is temporal coupling. Return the new value instead, unless filling %s is the intended contract.", param, param)
}

func adviceOfADeclaredOutParameter(param string) string {
	return fmt.Sprintf("Callers that read %s after this call depend on it having run first. That is temporal coupling. This void function declares %s as its output. If intended, mark the parameters it only reads as readonly so the contract is machine-checkable.", param, param)
}

type adviceRow struct {
	language       semantics.Language
	path           string
	source         string
	name           string
	param          string
	confidence     string
	recommendation func(param string) string
}

func mutationAdviceOf(row adviceRow) []semantics.Finding {
	GinkgoHelper()
	result, err := mustAnalyzer().AnalyzeBytes(context.Background(), semantics.FileInput{Path: row.path, Language: row.language, Content: []byte(row.source)})
	Expect(err).NotTo(HaveOccurred())
	Expect(result).NotTo(BeNil())
	var mutations []semantics.Finding
	for _, finding := range result.Findings {
		if finding.Kind == "mutates_input" {
			mutations = append(mutations, finding)
		}
	}
	return mutations
}

const goHeader = "package p\n\ntype H struct{ N int }\n\n"

var _ = Describe("The advice of a mutates_input finding names temporal coupling and follows what the function returns (GitHub issue #1066)", func() {
	DescribeTable("one function with one write through one parameter",
		func(row adviceRow) {
			findings := mutationAdviceOf(row)

			Expect(findings).To(HaveLen(1), "%+v", findings)
			Expect(findings[0].Name).To(Equal(row.name))
			Expect(findings[0].Evidence).To(Equal("writes through parameter "+row.param), "evidence is hashed into the fingerprint and does not change")
			Expect(findings[0].Confidence).To(Equal(row.confidence))
			Expect(findings[0].Recommendation).To(Equal(row.recommendation(row.param)))
		},
		Entry("Go, a pointer parameter, no result", adviceRow{
			language: semantics.LanguageGo, path: "example.go", name: "Fill:h", param: "h", confidence: "medium", recommendation: adviceWhenTheWriteIsTheOnlyEffect,
			source: goHeader + "func Fill(h *H) { h.N = 1 }\n",
		}),
		Entry("Go, a pointer parameter, an error-only result", adviceRow{
			language: semantics.LanguageGo, path: "example.go", name: "Fill:h", param: "h", confidence: "medium", recommendation: adviceWhenTheWriteIsTheOnlyEffect,
			source: goHeader + "func Fill(h *H) error { h.N = 1; return nil }\n",
		}),
		Entry("Go, a pointer parameter, a named error-only result", adviceRow{
			language: semantics.LanguageGo, path: "example.go", name: "Fill:h", param: "h", confidence: "medium", recommendation: adviceWhenTheWriteIsTheOnlyEffect,
			source: goHeader + "func Fill(h *H) (err error) { h.N = 1; return }\n",
		}),
		Entry("Go, a pointer parameter, a result that is not an error", adviceRow{
			language: semantics.LanguageGo, path: "example.go", name: "Fill:h", param: "h", confidence: "medium", recommendation: adviceWhenTheFunctionAlsoReturnsAValue,
			source: goHeader + "func Fill(h *H) int { h.N = 1; return h.N }\n",
		}),
		Entry("Go, a pointer parameter, a value and an error", adviceRow{
			language: semantics.LanguageGo, path: "example.go", name: "Fill:h", param: "h", confidence: "medium", recommendation: adviceWhenTheFunctionAlsoReturnsAValue,
			source: goHeader + "func Fill(h *H) (int, error) { h.N = 1; return h.N, nil }\n",
		}),
		Entry("Go, a method, a pointer parameter, no result", adviceRow{
			language: semantics.LanguageGo, path: "example.go", name: "Fill:h", param: "h", confidence: "medium", recommendation: adviceWhenTheWriteIsTheOnlyEffect,
			source: goHeader + "type S struct{}\n\nfunc (S) Fill(h *H) { h.N = 1 }\n",
		}),
		Entry("Go, a slice parameter, no result", adviceRow{
			language: semantics.LanguageGo, path: "example.go", name: "Fill:items", param: "items", confidence: "medium", recommendation: adviceWhenTheWriteIsTheOnlyEffect,
			source: "package p\n\nfunc Fill(items []int) { items[0] = 1 }\n",
		}),
		Entry("Go, a map parameter, a result", adviceRow{
			language: semantics.LanguageGo, path: "example.go", name: "Fill:m", param: "m", confidence: "medium", recommendation: adviceWhenTheFunctionAlsoReturnsAValue,
			source: "package p\n\nfunc Fill(m map[string]int) int { m[\"a\"] = 1; return len(m) }\n",
		}),
		Entry("TypeScript, a declared out-parameter of a void function", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "collect:out", param: "out", confidence: "low", recommendation: adviceOfADeclaredOutParameter,
			source: "export function collect(out: string[]): void { out.push(\"a\"); }\n",
		}),
		Entry("TypeScript, a mutation in a function that declares a result", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "collectAndReturn:out", param: "out", confidence: "medium", recommendation: adviceWhenTheFunctionAlsoReturnsAValue,
			source: "export function collectAndReturn(out: string[]): string[] { out.push(\"a\"); return out; }\n",
		}),
		Entry("TypeScript, a void function whose parameter declares no type", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "collect:out", param: "out", confidence: "medium", recommendation: adviceWhenTheWriteIsTheOnlyEffect,
			source: "export function collect(out): void { out.push(\"a\"); }\n",
		}),
		Entry("TypeScript, a function that declares no return type", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "collect:out", param: "out", confidence: "medium", recommendation: adviceWhenTheReturnTypeIsNotDeclared,
			source: "export function collect(out: string[]) { out.push(\"a\"); }\n",
		}),
		Entry("TypeScript, a Promise<void> function has no result, though it is not a declared output", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "collect:out", param: "out", confidence: "medium", recommendation: adviceWhenTheWriteIsTheOnlyEffect,
			source: "export async function collect(out: string[]): Promise<void> { out.push(\"a\"); }\n",
		}),
		Entry("TypeScript, a Promise of a value is a result", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "collect:out", param: "out", confidence: "medium", recommendation: adviceWhenTheFunctionAlsoReturnsAValue,
			source: "export async function collect(out: string[]): Promise<string> { out.push(\"a\"); return \"a\"; }\n",
		}),
		Entry("TypeScript, a Promise with a second type argument is not Promise<void>", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "collect:out", param: "out", confidence: "medium", recommendation: adviceWhenTheFunctionAlsoReturnsAValue,
			source: "export function collect(out: string[]): Promise<void, string> { out.push(\"a\"); return Promise.resolve(); }\n",
		}),
		Entry("TypeScript, a void type argument of another generic is a result", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "collect:out", param: "out", confidence: "medium", recommendation: adviceWhenTheFunctionAlsoReturnsAValue,
			source: "export function collect(out: string[]): Array<void> { out.push(\"a\"); return []; }\n",
		}),
		Entry("TypeScript, a write that contradicts a readonly member of a void function's parameter", adviceRow{
			language: semantics.LanguageTypeScript, path: "example.ts", name: "rename:cfg", param: "cfg", confidence: "medium", recommendation: adviceWhenTheWriteIsTheOnlyEffect,
			source: "export function rename(cfg: { readonly name: string }): void { cfg.name = \"x\"; }\n",
		}),
	)

	When("a pointer parameter is only read", func() {
		It("is not a finding", func() {
			findings := mutationAdviceOf(adviceRow{
				language: semantics.LanguageGo, path: "example.go",
				source: goHeader + "func Read(h *H) int { return h.N }\n",
			})

			Expect(findings).To(BeEmpty())
		})
	})

	When("a function has two parameters and writes through one", func() {
		It("gives the advice for the one it writes through, naming that parameter", func() {
			findings := mutationAdviceOf(adviceRow{
				language: semantics.LanguageGo, path: "example.go",
				source: goHeader + "func Fill(a *H, b *H) { a.N = b.N }\n",
			})

			Expect(findings).To(HaveLen(1))
			Expect(findings[0].Name).To(Equal("Fill:a"))
			Expect(findings[0].Recommendation).To(Equal(adviceWhenTheWriteIsTheOnlyEffect("a")))
		})
	})
})
