package evalmanifest_test

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

const definitionBasis = `"basis":"#268"`

var _ = Describe("the assertions a fire row can make beyond its place (#782)", func() {
	It("reads every field of a fully described fire row", func() {
		manifest, err := parseRows(row("collect", "fire",
			`"row_kind":"seeded","scope":"function","subject":"collect:out","lines":[12,48],"language":"typescript",`+
				`"count":1,"confidence":"low","recommendation":{"contains":["out-parameter"],"excludes":["Return a copy"]},`+definitionBasis))

		Expect(err).NotTo(HaveOccurred())
		Expect(manifest.Rows).To(HaveLen(1))
		got := manifest.Rows[0]
		Expect(got.Expect).To(Equal(evalmanifest.Fire))
		Expect(got.RowKind).To(Equal("seeded"))
		Expect(got.Scope).To(Equal("function"))
		Expect(got.Subject).To(HaveValue(Equal("collect:out")))
		Expect(got.Lines).To(Equal([]int{12, 48}))
		Expect(got.Language).To(Equal("typescript"))
		Expect(got.Count).To(HaveValue(Equal(1)))
		Expect(got.Confidence).To(HaveValue(Equal("low")))
		Expect(got.Recommendation).To(Equal(&evalmanifest.RecommendationAssertion{Contains: []string{"out-parameter"}, Excludes: []string{"Return a copy"}}))
		Expect(got.Basis).To(Equal("#268"))
	})

	Describe("count: how many findings Coach reports for the row's (rule, path, subject)", func() {
		It("accepts a positive count with a basis, and a row with no count", func() {
			_, err := parseRows(row("r1", "fire", `"count":2`, definitionBasis), row("r2", "fire"))

			Expect(err).NotTo(HaveOccurred())
		})

		DescribeTable("rejects a count that is not a positive whole number",
			func(count string) {
				_, err := parseRows(row("r1", "fire", `"count":`+count, definitionBasis))

				Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", "count")))
			},
			Entry("zero, which is what must_not_fire says", "0"),
			Entry("a negative number", "-1"),
		)

		It("rejects a count that is not a whole number at all", func() {
			_, err := parseRows(row("r1", "fire", `"count":1.5`, definitionBasis))

			Expect(err).To(MatchError(ContainSubstring("count")))
		})
	})

	Describe("confidence", func() {
		DescribeTable("accepts Coach's three confidences", func(confidence string) {
			_, err := parseRows(row("r1", "fire", `"confidence":"`+confidence+`"`, definitionBasis))

			Expect(err).NotTo(HaveOccurred())
		},
			Entry("low", "low"), Entry("medium", "medium"), Entry("high", "high"))

		DescribeTable("rejects anything else", func(confidence string) {
			_, err := parseRows(row("r1", "fire", `"confidence":"`+confidence+`"`, definitionBasis))

			Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", "confidence")))
		},
			Entry("a number word", "0.5"), Entry("another case", "Low"), Entry("empty", ""))
	})

	Describe("recommendation: fragments of the advice, never the whole sentence", func() {
		It("accepts fragments the advice must hold and fragments it must not", func() {
			_, err := parseRows(row("r1", "fire",
				`"recommendation":{"contains":["out-parameter","readonly"],"excludes":["Return a copy"]}`, definitionBasis))

			Expect(err).NotTo(HaveOccurred())
		})

		DescribeTable("accepts an assertion that only requires, or only forbids",
			func(assertion string) {
				_, err := parseRows(row("r1", "fire", `"recommendation":`+assertion, definitionBasis))

				Expect(err).NotTo(HaveOccurred())
			},
			Entry("only contains", `{"contains":["out-parameter"]}`),
			Entry("only excludes", `{"excludes":["Return a copy"]}`),
		)

		DescribeTable("rejects an assertion that says nothing, or says it badly",
			func(assertion string) {
				_, err := parseRows(row("r1", "fire", `"recommendation":`+assertion, definitionBasis))

				Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", "recommendation")))
			},
			Entry("no fragments", `{}`),
			Entry("an empty list", `{"contains":[]}`),
			Entry("an empty fragment", `{"contains":[""]}`),
			Entry("a fragment that is only blanks", `{"excludes":["   "]}`),
			Entry("an excluded fragment that is a whole sentence", `{"excludes":["Return a copy instead of mutating the caller's value, or document/rename this function to make the in-place mutation explicit."]}`),
			Entry("a whole sentence, longer than a fragment", `{"contains":["Return a copy instead of mutating the caller's value, or document/rename this function to make the in-place mutation explicit."]}`),
		)

		DescribeTable("holds the contains fragments of a row together to 80 characters, so that Coach's sentence cannot be split into pieces",
			func(fragments []string, accepted bool) {
				quoted := make([]string, len(fragments))
				for i, fragment := range fragments {
					quoted[i] = `"` + fragment + `"`
				}
				_, err := parseRows(row("r1", "fire", `"recommendation":{"contains":[`+strings.Join(quoted, ",")+`]}`, definitionBasis))

				if accepted {
					Expect(err).NotTo(HaveOccurred())
					return
				}
				Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", "recommendation")))
			},
			Entry("two fragments of 40 characters", []string{strings.Repeat("a", 40), strings.Repeat("b", 40)}, true),
			Entry("two fragments of 40 and 41 characters", []string{strings.Repeat("a", 40), strings.Repeat("b", 41)}, false),
			Entry("two fragments of 40 and 41 characters of two bytes each", []string{strings.Repeat("é", 40), strings.Repeat("é", 41)}, false),
			Entry("two fragments of 40 characters of two bytes each", []string{strings.Repeat("é", 40), strings.Repeat("é", 40)}, true),
			Entry("Coach's advice split into two fragments", []string{"Return a copy instead of mutating the caller's value,", "or document/rename this function to make the in-place mutation explicit."}, false),
		)

		It("holds each excludes fragment to 80 characters, and does not add them together", func() {
			_, err := parseRows(row("r1", "fire", `"recommendation":{"excludes":["`+strings.Repeat("a", 80)+`","`+strings.Repeat("b", 80)+`"]}`, definitionBasis))

			Expect(err).NotTo(HaveOccurred())
		})

		It("does not add the excludes fragments to the contains fragments", func() {
			_, err := parseRows(row("r1", "fire", `"recommendation":{"contains":["`+strings.Repeat("a", 80)+`"],"excludes":["`+strings.Repeat("b", 80)+`"]}`, definitionBasis))

			Expect(err).NotTo(HaveOccurred())
		})

		DescribeTable("holds a fragment to 80 characters, counted as characters and not as bytes",
			func(fragment string, accepted bool) {
				_, err := parseRows(row("r1", "fire", `"recommendation":{"contains":["`+fragment+`"]}`, definitionBasis))

				if accepted {
					Expect(err).NotTo(HaveOccurred())
					return
				}
				Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", "recommendation")))
			},
			Entry("80 characters", strings.Repeat("a", 80), true),
			Entry("81 characters", strings.Repeat("a", 81), false),
			Entry("80 characters of two bytes each", strings.Repeat("é", 80), true),
			Entry("81 characters of two bytes each", strings.Repeat("é", 81), false),
		)
	})

	Describe("the kinds that assert nothing about a finding", func() {
		DescribeTable("rejects count, confidence and a recommendation on a row that is not a fire row",
			func(kind, member, field string) {
				_, err := parseRows(row("r1", kind, member, definitionBasis))

				Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", field)))
			},
			Entry("a count on must_not_fire", "must_not_fire", `"count":1`, "count"),
			Entry("a confidence on must_not_fire", "must_not_fire", `"confidence":"low"`, "confidence"),
			Entry("a recommendation on must_not_fire", "must_not_fire", `"recommendation":{"contains":["x"]}`, "recommendation"),
			Entry("a count on known_miss", "known_miss", `"count":1`, "count"),
			Entry("a confidence on known_miss", "known_miss", `"confidence":"low"`, "confidence"),
			Entry("a recommendation on contested", "contested", `"recommendation":{"excludes":["x"]}`, "recommendation"),
			Entry("a confidence on contested", "contested", `"confidence":"high"`, "confidence"),
		)
	})

	Describe("the basis: expectations come from a published definition, never from Coach's output (design section 6, item 5)", func() {
		DescribeTable("is required for each assertion that grades a finding",
			func(member string) {
				_, err := parseRows(row("r1", "fire", member))

				Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", "basis")))
			},
			Entry("a count", `"count":1`),
			Entry("a confidence", `"confidence":"low"`),
			Entry("a recommendation", `"recommendation":{"contains":["out-parameter"]}`),
		)

		It("is not required of a row that only says where Coach fires", func() {
			_, err := parseRows(row("r1", "fire"), row("r2", "must_not_fire"), row("r3", "known_miss"), row("r4", "contested"))

			Expect(err).NotTo(HaveOccurred())
		})

		DescribeTable("accepts a pointer to a published definition",
			func(basis string) {
				_, err := parseRows(row("r1", "fire", `"confidence":"low","basis":"`+basis+`"`))

				Expect(err).NotTo(HaveOccurred())
			},
			Entry("a section of the CLI contract", "docs/cli-codesignal.md#rule-ids"),
			Entry("the design", "docs/evaluation/agentic-eval-design.md#6-generated-programs-and-fixtures"),
			Entry("a document", "docs/cli-codesignal.md"),
			Entry("an issue", "#268"),
		)

		DescribeTable("rejects anything that points at what Coach did",
			func(basis string) {
				_, err := parseRows(row("r1", "fire", `"confidence":"low","basis":"`+basis+`"`))

				Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", "basis")))
			},
			Entry("an empty basis", ""),
			Entry("Coach's output, in words", "the output of coach codesignal at HEAD"),
			Entry("a recorded run", "eval/ledger/runs.jsonl"),
			Entry("a census record", "eval/census/coach-self/records.jsonl"),
			Entry("a report file", "report.json"),
			Entry("a path outside docs", "pkg/codesignal/rule_hidden_input_mutation.go"),
			Entry("an issue pointer with an acceptance criterion after it", "#268 AC-2"),
			Entry("a docs pointer with words after it", "docs/cli-codesignal.md Rule IDs, TypeScript mutates_input"),
			Entry("a pointer that says it was copied from a run", "#1 copied from coach codesignal --format json run 2026-11-29"),
			Entry("a pointer and a second pointer", "#268 #269"),
			Entry("an issue pointer with trailing blanks", "#268 "),
			Entry("a docs pointer with an anchor and words after it", "docs/cli-codesignal.md#rule-ids copied from coach run"),
			Entry("a docs pointer with an anchor and a second line", `docs/a.md#x\nanything`),
			Entry("a docs pointer with an anchor and a carriage return", `docs/a.md#x\ranything`),
			Entry("a docs pointer without an anchor and a second line", `docs/a.md\nanything`),
			Entry("an issue pointer and a second line", `#268\nanything`),
			Entry("an anchor that climbs out of docs", "docs/a.md#../../pkg"),
			Entry("an anchor with a slash", "docs/a.md#a/b"),
			Entry("an anchor with a space inside", "docs/a.md#a b"),
			Entry("an empty anchor", "docs/a.md#"),
			Entry("words before an issue pointer", "see the coach output #981"),
			Entry("a source path before a docs pointer", "pkg/semantics/foo.go docs/a.md"),
			Entry("a docs path that climbs out of docs", "docs/../README.md"),
			Entry("a docs path that climbs out and back in", "docs/a/../../pkg/x.md#anchor"),
			Entry("an issue pointer followed by a second line", `#268\nthe output of coach codesignal at HEAD`),
			Entry("an issue pointer followed by a carriage return", `#268\rthe output of coach codesignal at HEAD`),
			Entry("a docs pointer followed by a second line", `docs/cli-codesignal.md\r\nanything`),
		)
	})
})
