package semantics_test

import (
	"context"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// todaysMutatesInputConfidence is the confidence GitHub issue #268 says every mutates_input finding carries before the
// change, and the one its acceptance criteria 4 to 6 require to be kept. The advice of a finding that is not a declared
// out-parameter used to be one fixed sentence; since #1066 it names temporal coupling and follows the result shape.
const todaysMutatesInputConfidence = "medium"

var returnInstruction = regexp.MustCompile(`(?i)\breturn\b`)

var confidenceRank = map[string]int{"low": 1, "medium": 2, "high": 3}

func analyzeTypeScriptMutations(source string) []semantics.Finding {
	GinkgoHelper()
	result, err := mustAnalyzer().AnalyzeBytes(context.Background(), semantics.FileInput{
		Path:     "example.ts",
		Language: semantics.LanguageTypeScript,
		Content:  []byte(source),
	})
	Expect(err).NotTo(HaveOccurred())
	Expect(result).NotTo(BeNil())
	Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))

	var mutations []semantics.Finding
	for _, finding := range result.Findings {
		if finding.Kind == "mutates_input" {
			mutations = append(mutations, finding)
		}
	}
	return mutations
}

func mutationNamed(findings []semantics.Finding, name string) semantics.Finding {
	GinkgoHelper()
	for _, finding := range findings {
		if finding.Name == name {
			return finding
		}
	}
	Fail("no mutates_input finding named " + name)
	return semantics.Finding{}
}

func expectKeepsTodaysAdvice(finding semantics.Finding) {
	GinkgoHelper()
	Expect(finding.Confidence).To(Equal(todaysMutatesInputConfidence))
	Expect(finding.Recommendation).To(ContainSubstring("temporal coupling"))
	Expect(finding.Recommendation).NotTo(ContainSubstring("as its output"), "a finding that is not a declared output does not get the declared-output advice")
}

func expectOutParameterAdvice(finding semantics.Finding) {
	GinkgoHelper()
	Expect(confidenceRank).To(HaveKey(finding.Confidence))
	Expect(confidenceRank[finding.Confidence]).To(BeNumerically("<", confidenceRank[todaysMutatesInputConfidence]),
		"a declared out-parameter is reported with lower confidence than today's %q", todaysMutatesInputConfidence)
	Expect(finding.Recommendation).NotTo(BeEmpty())
	Expect(finding.Recommendation).To(ContainSubstring("temporal coupling"))
	Expect(returnInstruction.MatchString(finding.Recommendation)).To(BeFalse(),
		"the advice must not tell the caller to return the value of a void function: %q", finding.Recommendation)
	Expect(finding.Recommendation).To(ContainSubstring("declares"))
	Expect(finding.Recommendation).To(ContainSubstring("as its output"))
	Expect(finding.Recommendation).To(ContainSubstring("readonly"))
}

var _ = Describe("TypeScript mutation of a declared out-parameter of a void function (GitHub issue #268)", func() {
	When("two functions differ only in their declared return type", func() {
		const source = `function collect(out: string[]): void { out.push("a"); }
function collectAndReturn(out: string[]): string[] { out.push("a"); return out; }
`

		It("reports both, and gives the void function lower confidence and advice that does not tell it to return", func() {
			findings := analyzeTypeScriptMutations(source)
			Expect(findings).To(HaveLen(2), "both mutations are still reported")

			expectOutParameterAdvice(mutationNamed(findings, "collect:out"))
			expectKeepsTodaysAdvice(mutationNamed(findings, "collectAndReturn:out"))
		})
	})

	When("the mutated parameter's declared type is readonly", func() {
		DescribeTable("the finding keeps today's confidence and advice, because the mutation contradicts the declared contract",
			func(source string) {
				findings := analyzeTypeScriptMutations(source)
				Expect(findings).To(HaveLen(1))

				expectKeepsTodaysAdvice(findings[0])
			},
			Entry("a readonly array type", `function collect(out: readonly string[]): void { out.push("a"); }`),
			Entry("ReadonlyArray", `function collect(out: ReadonlyArray<string>): void { out.push("a"); }`),
			Entry("Readonly of an object type", `function rename(out: Readonly<{ name: string }>): void { out.name = "a"; }`),
			Entry("ReadonlyMap", `function store(out: ReadonlyMap<string, number>): void { out.set("a", 1); }`),
			Entry("ReadonlySet", `function store(out: ReadonlySet<string>): void { out.add("a"); }`),
			Entry("a parenthesised readonly array", `function collect(out: (readonly string[])): void { out.push("a"); }`),
			Entry("a doubly parenthesised readonly array", `function collect(out: ((readonly string[]))): void { out.push("a"); }`),
			Entry("a parenthesised Readonly utility type", `function rename(out: (Readonly<{ name: string }>)): void { out.name = "a"; }`),
			Entry("a readonly array first in a union", `function collect(out: readonly string[] | null): void { out.push("a"); }`),
			Entry("a readonly array last in a union", `function collect(out: null | readonly string[]): void { out.push("a"); }`),
			Entry("Readonly of an array in a union", `function collect(out: Readonly<string[]> | null): void { out.push("a"); }`),
			Entry("ReadonlyArray in a union", `function collect(out: ReadonlyArray<string> | undefined): void { out.push("a"); }`),
			Entry("a parenthesised readonly array in a union", `function collect(out: (readonly string[]) | null): void { out.push("a"); }`),
			Entry("a readonly array in an intersection", `function collect(out: ReadonlyArray<string> & string[]): void { out.push("a"); }`),
		)

		It("still takes a union or an intersection with no readonly member for a declared output", func() {
			for _, source := range []string{
				`function collect(out: string[] | null): void { out.push("a"); }`,
				`function collect(out: string[] & { tag: string }): void { out.push("a"); }`,
			} {
				findings := analyzeTypeScriptMutations(source)
				Expect(findings).To(HaveLen(1), source)

				expectOutParameterAdvice(findings[0])
			}
		})

		It("still takes a parenthesised mutable type for a declared output", func() {
			findings := analyzeTypeScriptMutations(`function collect(out: (string[])): void { out.push("a"); }`)
			Expect(findings).To(HaveLen(1))

			expectOutParameterAdvice(findings[0])
		})

		It("does not take a type that is only named like a readonly one for a readonly type", func() {
			findings := analyzeTypeScriptMutations(`function collect(out: ReadonlyArray[]): void { out.push(null); }`)
			Expect(findings).To(HaveLen(1))

			expectOutParameterAdvice(findings[0])
		})
	})

	When("a method or a function-like value declares the void return type", func() {
		DescribeTable("each is an out-parameter, and its sibling that returns a value keeps today's advice",
			func(source, voidName, valueName string) {
				findings := analyzeTypeScriptMutations(source)
				Expect(findings).To(HaveLen(2))

				expectOutParameterAdvice(mutationNamed(findings, voidName))
				expectKeepsTodaysAdvice(mutationNamed(findings, valueName))
			},
			Entry("a class method",
				`class Collector {
  collect(out: string[]): void { out.push("a"); }
  collectAndReturn(out: string[]): string[] { out.push("a"); return out; }
}`, "collect:out", "collectAndReturn:out"),
			Entry("an arrow function",
				`const collect = (out: string[]): void => { out.push("a"); };
const collectAndReturn = (out: string[]): string[] => { out.push("a"); return out; };`,
				"collect/<func lit>:out", "collectAndReturn/<func lit>:out"),
			Entry("a function expression",
				`const collect = function (out: string[]): void { out.push("a"); };
const collectAndReturn = function (out: string[]): string[] { out.push("a"); return out; };`,
				"collect/<func lit>:out", "collectAndReturn/<func lit>:out"),
		)
	})

	When("a mutation other than a mutating method call writes to the declared out-parameter", func() {
		DescribeTable("it is an out-parameter all the same",
			func(source string) {
				findings := analyzeTypeScriptMutations(source)
				Expect(findings).To(HaveLen(1))

				expectOutParameterAdvice(findings[0])
			},
			Entry("a property assignment", `function fill(out: { count: number }): void { out.count = 1; }`),
			Entry("an index assignment", `function fill(out: number[]): void { out[0] = 1; }`),
			Entry("an increment", `function fill(out: { count: number }): void { out.count++; }`),
			Entry("a delete", `function clear(out: { count?: number }): void { delete out.count; }`),
		)
	})

	When("the declared return type does not make the parameter the only output", func() {
		DescribeTable("the finding keeps today's confidence and advice",
			func(source string) {
				findings := analyzeTypeScriptMutations(source)
				Expect(findings).To(HaveLen(1))

				expectKeepsTodaysAdvice(findings[0])
			},
			Entry("no declared return type, which is never inferred", `function collect(out: string[]) { out.push("a"); }`),
			Entry("an arrow function with no declared return type", `const collect = (out: string[]) => { out.push("a"); };`),
			Entry("a promise of void, which is not void", `async function collect(out: string[]): Promise<void> { out.push("a"); }`),
			Entry("a number", `function collect(out: string[]): number { return out.push("a"); }`),
			Entry("a boolean", `function collect(out: string[]): boolean { out.push("a"); return true; }`),
			Entry("a declared value that happens to be undefined", `function collect(out: string[]): undefined { out.push("a"); return undefined; }`),
			Entry("a parameter with no declared type at all", `function collect(out): void { out.push("a"); }`),
		)
	})

	When("the parameter's annotation is an inline object type and the function assigns to a member that annotation declares readonly", func() {
		DescribeTable("the finding keeps today's confidence and advice, because the write contradicts the declared contract",
			func(source string) {
				findings := analyzeTypeScriptMutations(source)
				Expect(findings).To(HaveLen(1))

				expectKeepsTodaysAdvice(findings[0])
			},
			Entry("an assignment", `function rename(cfg: { readonly name: string }): void { cfg.name = "a"; }`),
			Entry("a compound assignment", `function grow(cfg: { readonly count: number }): void { cfg.count += 1; }`),
			Entry("an increment", `function grow(cfg: { readonly count: number }): void { cfg.count++; }`),
			Entry("a delete", `function clear(cfg: { readonly name?: string }): void { delete cfg.name; }`),
			Entry("one readonly member among others", `function rename(cfg: { id: string; readonly name: string; size: number }): void { cfg.name = "a"; }`),
			Entry("an object type in parentheses", `function rename(cfg: ({ readonly name: string })): void { cfg.name = "a"; }`),
			Entry("a string key in double quotes", `function rename(cfg: { readonly name: string }): void { cfg["name"] = "a"; }`),
			Entry("a string key in single quotes", `function rename(cfg: { readonly name: string }): void { cfg['name'] = "a"; }`),
			Entry("a parameter in parentheses", `function rename(cfg: { readonly name: string }): void { (cfg).name = "a"; }`),
			Entry("a parameter in two parentheses", `function rename(cfg: { readonly name: string }): void { ((cfg)).name = "a"; }`),
			Entry("a non-null parameter", `function rename(cfg: { readonly name: string }): void { cfg!.name = "a"; }`),
			Entry("a parameter in parentheses and a string key", `function rename(cfg: { readonly name: string }): void { (cfg)["name"] = "a"; }`),
			Entry("a parameter asserted with as", `function rename(cfg: { readonly name: string }): void { (cfg as { name: string }).name = "a"; }`),
			Entry("a parameter asserted with an angle bracket", `function rename(cfg: { readonly name: string }): void { (<{ name: string }>cfg).name = "a"; }`),
			Entry("a parameter that satisfies a type", `function rename(cfg: { readonly name: string }): void { (cfg satisfies { readonly name: string }).name = "a"; }`),
			Entry("a parameter asserted twice", `function rename(cfg: { readonly name: string }): void { (cfg as unknown as { name: string }).name = "a"; }`),
			Entry("a non-null parameter asserted", `function rename(cfg: { readonly name: string }): void { ((cfg as { name: string })!).name = "a"; }`),
			Entry("a string key through an assertion", `function rename(cfg: { readonly name: string }): void { (cfg as { name: string })["name"] = "a"; }`),
			Entry("an increment through an assertion", `function grow(cfg: { readonly count: number }): void { (cfg as { count: number }).count++; }`),
			Entry("a delete through an assertion", `function clear(cfg: { readonly name?: string }): void { delete (cfg as { name?: string }).name; }`),
			Entry("a member declared with a single-quoted key", `function rename(cfg: { readonly 'name': string }): void { cfg.name = "a"; }`),
			Entry("a member declared with a double-quoted key", `function rename(cfg: { readonly "name": string }): void { cfg.name = "a"; }`),
			Entry("a member whose name is not an identifier", `function rename(cfg: { readonly "first-name": string }): void { cfg["first-name"] = "a"; }`),
			Entry("an increment through a string key", `function grow(cfg: { readonly count: number }): void { cfg["count"]++; }`),
			Entry("a delete through a string key", `function clear(cfg: { readonly name?: string }): void { delete cfg["name"]; }`),
			Entry("a destructuring assignment target", `function rename(cfg: { readonly name: string }, source: { value: string }): void { ({ value: cfg.name } = source); }`),
		)

		DescribeTable("keeps it for the whole finding when the function also writes to a member that is not readonly, in either order",
			func(source string) {
				findings := analyzeTypeScriptMutations(source)
				Expect(findings).To(HaveLen(1), "the writes through one parameter are one finding")
				Expect(findings[0].RelatedLocations).To(HaveLen(2))

				expectKeepsTodaysAdvice(findings[0])
			},
			Entry("the readonly member first", `function rename(cfg: { readonly id: string; name: string }): void {
  cfg.id = "a";
  cfg.name = "b";
}`),
			Entry("the readonly member last", `function rename(cfg: { readonly id: string; name: string }): void {
  cfg.name = "b";
  cfg.id = "a";
}`),
		)
	})

	When("the receiver of a write to a readonly member is spelled with any wrapper the root resolver unwraps", func() {
		// The root resolver (which makes the write a finding at all) and the written-member reading (which makes it contradict
		// the declared type) unwrap one set of expressions. A spelling that one reads and the other does not is reported low, or
		// not at all, so this row fails whenever the two sets differ.
		DescribeTable("it is reported, and it keeps today's confidence and advice, as the bare receiver does",
			func(receiver string) {
				findings := analyzeTypeScriptMutations(`function rename(cfg: { readonly name: string }): void { ` + receiver + `.name = "a"; }`)

				Expect(findings).To(HaveLen(1), "the root resolver reads %s", receiver)
				expectKeepsTodaysAdvice(findings[0])
			},
			Entry("the bare receiver", "cfg"),
			Entry("parentheses", "(cfg)"),
			Entry("a non-null assertion", "cfg!"),
			Entry("as", "(cfg as { name: string })"),
			Entry("an angle-bracket assertion", "(<{ name: string }>cfg)"),
			Entry("satisfies", "(cfg satisfies { readonly name: string })"),
			Entry("all of them at once", "((<{ name: string }>((cfg as unknown as { name: string })!)))"),
		)
	})

	When("a write does not assign to a member that the inline object type declares readonly", func() {
		DescribeTable("it is an out-parameter all the same",
			func(source string) {
				findings := analyzeTypeScriptMutations(source)
				Expect(findings).To(HaveLen(1))

				expectOutParameterAdvice(findings[0])
			},
			Entry("a member that is not readonly", `function rename(cfg: { readonly id: string; name: string }): void { cfg.name = "a"; }`),
			Entry("a mutating call through a readonly member, whose binding is readonly and whose array is not",
				`function collect(cfg: { readonly list: string[] }): void { cfg.list.push("a"); }`),
			Entry("a mutating call on the parameter itself named like a readonly member",
				`function run(cfg: { readonly push: (item: string) => void }): void { cfg.push("a"); }`),
			Entry("an element written through a readonly member", `function fill(cfg: { readonly list: number[] }): void { cfg.list[0] = 1; }`),
			Entry("a member of a nested inline type", `function rename(cfg: { inner: { readonly name: string } }): void { cfg.inner.name = "a"; }`),
			Entry("a member named like a readonly one, one level down", `function rename(cfg: { readonly name: string; inner: { name: string } }): void { cfg.inner.name = "a"; }`),
			Entry("a member written through a computed index, which would need the value of the index", `function rename(cfg: { readonly name: string }, key: string): void { cfg[key] = "a"; }`),
			Entry("a string key with no text, when a member has a numeric name", `function rename(cfg: { readonly 0: string }): void { cfg[""] = "a"; }`),
			Entry("a write key with an escape sequence, whose last part is a member's name", `function rename(cfg: { readonly b: string }): void { cfg["a\nb"] = "x"; }`),
			Entry("a write key with an escape sequence, whose first part is a member's name", `function rename(cfg: { readonly b: string }): void { cfg["b\nz"] = "x"; }`),
			Entry("a write key with an escape sequence, in single quotes", `function rename(cfg: { readonly b: string }): void { cfg['a\tb'] = "x"; }`),
			Entry("a member declared with an escape sequence in its key, written by the last part", `function rename(cfg: { readonly "a\nb": string }): void { cfg["b"] = "x"; }`),
			Entry("a member declared with an escape sequence in its key, written by the first part", `function rename(cfg: { readonly "a\nb": string }): void { cfg["a"] = "x"; }`),
			Entry("a write key with two escape sequences, whose last part is a member's name", `function rename(cfg: { readonly c: string }): void { cfg["a\nb\tc"] = "x"; }`),
			Entry("a member declared with two escape sequences in its key", `function rename(cfg: { readonly "a\nb\tc": string }): void { cfg["c"] = "x"; }`),
			Entry("a write key with a four-digit Unicode escape, whose value is a member's name", `function rename(cfg: { readonly aB: string }): void { cfg["a\u0042"] = "x"; }`),
			Entry("a write key with a four-digit Unicode escape, whose last part is a member's name", `function rename(cfg: { readonly b: string }): void { cfg["a\u0041b"] = "x"; }`),
			Entry("a write key with a braced Unicode escape", `function rename(cfg: { readonly aB: string }): void { cfg["a\u{42}"] = "x"; }`),
			Entry("a write key with a hexadecimal escape", `function rename(cfg: { readonly aB: string }): void { cfg["a\x42"] = "x"; }`),
			Entry("a member declared with a four-digit Unicode escape in its key, written by its value", `function rename(cfg: { readonly "a\u0042": string }): void { cfg["aB"] = "x"; }`),
			Entry("a numeric index, which is not a string key", `function rename(cfg: { readonly 0: string }): void { cfg[0] = "x"; }`),
			Entry("a computed index when a member has the empty name", `function rename(cfg: { readonly "": string }, key: string): void { cfg[key] = "a"; }`),
			Entry("a member written through a string key that no member of the type has", `function rename(cfg: { readonly name: string }): void { cfg["other"] = "a"; }`),
			Entry("an element of a parameter in parentheses, past the first member", `function fill(cfg: { readonly list: number[] }): void { (cfg).list[0] = 1; }`),
			Entry("a member of a named type, which is not looked up", `interface Settings { readonly name: string }
function rename(cfg: Settings): void { cfg.name = "a"; }`),
			Entry("a member of a type alias, which is not looked up", `type Settings = { readonly name: string };
function rename(cfg: Settings): void { cfg.name = "a"; }`),
		)
	})

	When("a nested function mutates the void function's declared out-parameter", func() {
		It("attributes the mutation to the function that declares the parameter, so it is an out-parameter", func() {
			findings := analyzeTypeScriptMutations(`function collectAll(items: string[], out: string[]): void {
  items.forEach((item) => { out.push(item); });
}`)
			Expect(findings).To(HaveLen(1))

			expectOutParameterAdvice(findings[0])
		})
	})

	When("a method that is not a known mutating method is called on the parameter", func() {
		It("still reports nothing, because the set of mutating method names is unchanged", func() {
			Expect(analyzeTypeScriptMutations(`function rename(user: { setName(n: string): void }): void { user.setName("a"); }`)).To(BeEmpty())
		})
	})
})
