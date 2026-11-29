package main_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	attributeRule    = "state.hidden_input_mutation"
	attributePath    = "orders/reset.go"
	attributeSubject = "Reset:c"
	adviceReported   = "This parameter is a declared out-parameter; consider readonly on the parameters that are only read."
)

// rulesDocument is a Markdown file whose anchors GitHub renders as the rows below name them.
const rulesDocument = "# Rules\n\n## state.hidden_input_mutation\n\nText.\n\n## Repeated\n\n## Repeated\n\n## `Code` and more ##\n\n## Rule 2 notes\n\n" +
	"## Rules — overview\n\n## It’s here\n\n## A [link text](https://example.com/x) heading\n\n" +
	"Setext title\n============\n\nSecond level setext\n-------------------\n\n" +
	"```sh\n# not a heading only a shell comment\n```\n\n~~~\n# tilde fenced comment\n~~~\n\n    # indented code comment\n\n" +
	"## Hyphen-ated word\n\nTwo line\nsetext title\n==========\n\n" +
	"````\n```\n# comment inside a longer fence\n````\n\n    indented line\n---\n\n" +
	"* starred item\n---\n\nParagraph before a fence\n```\ncode\n```\n---\n\n" +
	"```\n~~~\n# heading inside a backtick fence\n```\n\n    ```\n\n## Heading after an indented fence line\n\n" +
	"## Cafe\u0301 notes\n\n## 日本語 words\n\n## Item ٣ list\n"

type reportedSignal struct{ confidence, recommendation string }

// reportWithAttributes is a coach report whose signals carry the confidence and the advice coach gives them.
func reportWithAttributes(signals ...reportedSignal) string {
	var entries []string
	for _, signal := range signals {
		entry, _ := json.Marshal(map[string]string{
			"rule_id": attributeRule, "path": attributePath, "subject": attributeSubject,
			"confidence": signal.confidence, "recommendation": signal.recommendation,
		})
		entries = append(entries, string(entry))
	}
	return `{"signals":[` + strings.Join(entries, ",") + `]}`
}

// expectedWith is a covered fixture whose bad variant expects one finding, with the extra JSON members given.
func expectedWith(members string) string {
	if members != "" {
		members = "," + members
	}
	return `{"id":"reset","name":"Reset","source":"Meyer","seed":"none","status":"covered","expect":{"bad":[{"rule_id":"` +
		attributeRule + `","path":"` + attributePath + `","subject":"` + attributeSubject + `"` + members + `}],"good":"none"}}`
}

var _ = Describe("coach-eval antipatterns: the confidence and the advice of an expected finding (GitHub issue #986)", func() {
	var fixtures string

	BeforeEach(func() { fixtures = GinkgoT().TempDir() })

	run := func(expect string, reported ...reportedSignal) generateOutcome {
		writeFixture(fixtures, "reset", expect, variantFiles(reportWithAttributes(reported...), nil), variantFiles(reportOf(), nil))
		return runAntipatterns(fixtures, cannedCoach())
	}
	low := reportedSignal{"low", adviceReported}
	medium := reportedSignal{"medium", "Return a copy instead of mutating the caller's value."}

	DescribeTable("passes when what the expectation states is met, and ignores what it does not state",
		func(members string, reported reportedSignal) {
			outcome := run(expectedWith(members), reported)

			Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		},
		Entry("no attribute stated, any confidence and advice", "", medium),
		Entry("the confidence met", `"confidence":"low","basis":"#268"`, low),
		Entry("a fragment the advice holds", `"recommendation":{"contains":["out-parameter"]},"basis":"#268"`, low),
		Entry("a fragment the advice must not hold, and it does not", `"recommendation":{"excludes":["Return a copy"]},"basis":"#268"`, low),
		Entry("all of them, with a count", `"count":1,"confidence":"low","recommendation":{"contains":["readonly"],"excludes":["Return a copy"]},"basis":"#268"`, low),
	)

	DescribeTable("exits 1 and names the finding and what differs when a stated attribute is not met",
		func(members, differs string, reported reportedSignal) {
			outcome := run(expectedWith(members), reported)

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring(attributeSubject))
			Expect(outcome.stderr).To(ContainSubstring(differs))
		},
		Entry("the confidence differs", `"confidence":"low","basis":"#268"`, "confidence: expected low, got medium", medium),
		Entry("a fragment the advice must hold is missing", `"recommendation":{"contains":["out-parameter"]},"basis":"#268"`, `advice does not contain "out-parameter"`, medium),
		Entry("a fragment the advice must not hold is there", `"recommendation":{"excludes":["Return a copy"]},"basis":"#268"`, `advice contains "Return a copy"`, medium),
	)

	It("holds every reported signal of the finding to the stated attributes, not only the first", func() {
		outcome := run(expectedWith(`"count":2,"confidence":"low","basis":"#268"`), low, medium)

		Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("confidence: expected low, got medium"))
	})

	DescribeTable("exits 2 and names the fixture when the expectation is not one the schema allows",
		func(members, problem string) {
			outcome := run(expectedWith(members), low)

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("reset"))
			Expect(outcome.stderr).To(ContainSubstring(problem))
		},
		Entry("a confidence with no basis", `"confidence":"low"`, "basis"),
		Entry("advice with no basis", `"recommendation":{"contains":["readonly"]}`, "basis"),
		Entry("a confidence that is not low, medium or high", `"confidence":"urgent","basis":"#268"`, "urgent"),
		Entry("a fragment that is the whole sentence", fmt.Sprintf(`"recommendation":{"contains":[%q]},"basis":"#268"`, strings.Repeat("a", 81)), "80"),
		Entry("advice that asserts nothing", `"recommendation":{},"basis":"#268"`, "asserts nothing"),
		Entry("a basis that has words beside the pointer", `"confidence":"low","basis":"#268 copied from a run"`, "one pointer"),
		Entry("a member the schema does not define, which would otherwise be ignored", `"confidnce":"low"`, "confidnce"),
		Entry("a basis that points at a run", `"confidence":"low","basis":"eval/runs/42.json"`, "one pointer"),
	)

	It("exits 2 when two expected findings of one variant name one place and give it different counts", func() {
		entry := func(count int) string {
			return fmt.Sprintf(`{"rule_id":%q,"path":%q,"subject":%q,"count":%d,"basis":"#268"}`, attributeRule, attributePath, attributeSubject, count)
		}
		twice := `{"id":"reset","name":"Reset","source":"Meyer","seed":"none","status":"covered","expect":{"bad":[` + entry(1) + `,` + entry(2) + `],"good":"none"}}`

		outcome := run(twice, low)

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("reset"))
		Expect(outcome.stderr).To(ContainSubstring("count"))
	})

	It("holds the good variant's findings to the schema as it holds the bad variant's", func() {
		noBasis := strings.Replace(expectedWith(""), `"good":"none"`,
			`"good":[{"rule_id":"`+attributeRule+`","path":"`+attributePath+`","subject":"Other:c","confidence":"low"}]`, 1)

		outcome := run(noBasis, low)

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("good variant"))
		Expect(outcome.stderr).To(ContainSubstring("basis"))
	})

	Describe("a basis that points into docs/", func() {
		var repository string

		BeforeEach(func() {
			repository = GinkgoT().TempDir()
			Expect(os.MkdirAll(filepath.Join(repository, "docs"), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(repository, "docs", "rules.md"), []byte(rulesDocument), 0o644)).To(Succeed())
		})

		runWith := func(basis string) generateOutcome {
			writeFixture(fixtures, "reset", expectedWith(`"confidence":"low","basis":"`+basis+`"`), variantFiles(reportWithAttributes(low), nil), variantFiles(reportOf(), nil))
			return runAntipatterns(fixtures, cannedCoach(), "--repo", repository)
		}

		DescribeTable("passes when the file exists and the anchor, when there is one, is a heading of it",
			func(basis string) {
				Expect(runWith(basis).exitCode).To(Equal(0))
			},
			Entry("the file", "docs/rules.md"),
			Entry("a heading of the file", "docs/rules.md#statehidden_input_mutation"),
			Entry("the heading of a name that is used again, which GitHub numbers", "docs/rules.md#repeated-1"),
			Entry("a heading with code and closing marks, as GitHub writes its anchor", "docs/rules.md#code-and-more"),
			Entry("a heading with a digit in it", "docs/rules.md#rule-2-notes"),
			Entry("a heading with an em dash, whose anchor keeps the two spaces around it as hyphens", "docs/rules.md#rules--overview"),
			Entry("a heading with a typographic apostrophe, which the anchor drops", "docs/rules.md#its-here"),
			Entry("a heading with a link, whose anchor is the link's text", "docs/rules.md#a-link-text-heading"),
			Entry("a heading underlined with =", "docs/rules.md#setext-title"),
			Entry("a heading with a hyphen in it", "docs/rules.md#hyphen-ated-word"),
			Entry("a heading after a line of three backticks indented four spaces, which is code and not a fence", "docs/rules.md#heading-after-an-indented-fence-line"),
			Entry("a heading of two lines, underlined", "docs/rules.md#two-line-setext-title"),
			Entry("a heading underlined with -", "docs/rules.md#second-level-setext"),
			Entry("an issue, which is not looked up", "#268"),
		)

		DescribeTable("exits 2 and names the basis when what it points at is not there",
			func(basis string) {
				outcome := runWith(basis)

				Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
				Expect(outcome.stderr).To(ContainSubstring(basis))
			},
			Entry("a file that does not exist", "docs/missing.md"),
			Entry("an anchor the file has no heading for", "docs/rules.md#no-such-heading"),
			Entry("a numbered anchor past the headings of that name", "docs/rules.md#repeated-2"),
			Entry("a comment line inside a fenced code block, which is not a heading", "docs/rules.md#not-a-heading-only-a-shell-comment"),
			Entry("a comment line inside a ~~~ fence", "docs/rules.md#tilde-fenced-comment"),
			Entry("a heading inside a ``` fence that a line of ~~~ does not close", "docs/rules.md#heading-inside-a-backtick-fence"),
			Entry("a heading with a letter outside ASCII, whose anchor keeps the letter and so is not this one", "docs/rules.md#-words"),
			Entry("a heading with a combining mark, whose anchor keeps the mark and so is not this one", "docs/rules.md#cafe-notes"),
			Entry("a heading with a digit outside ASCII, whose anchor keeps the digit and so is not this one", "docs/rules.md#item--list"),
			Entry("a line of indented code", "docs/rules.md#indented-code-comment"),
			Entry("a comment line inside a fence of four backticks that a line of three does not close", "docs/rules.md#comment-inside-a-longer-fence"),
			Entry("a line of indented code, which a line of dashes does not turn into a heading", "docs/rules.md#indented-line"),
			Entry("a list item, which a line of dashes does not turn into a heading", "docs/rules.md#-starred-item"),
			Entry("a paragraph before a fence, which a line of dashes after the fence does not turn into a heading", "docs/rules.md#paragraph-before-a-fence"),
		)
	})
})
