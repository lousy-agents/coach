package noshow_test

import (
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const unmatchableRulePaths = "noshow/unmatchable-claude-rule-paths"

const (
	neverLoads  = "Claude Code never loads this rule."
	loadsForFew = "Claude Code loads this rule for few of the files it is meant for, if any."
	stillLoads  = "The rule still loads for its other patterns."
	matchesFew  = "so the pattern matches few or none of the files it is meant for."
	matchesNone = "so the pattern matches none of the files it is meant for."
)

func rulePaths(value string) string { return "---\npaths: " + value + "\n---\n" }

// unmatchable is what a finding of the rule says of one pattern: what is wrong, the pattern as Claude Code uses it, and where
// it is written, in which words.
type unmatchable struct {
	problem, subject string
	at               noshow.Range
	evidence         string
}

func expectUnmatchable(content string, want ...unmatchable) []noshow.Finding {
	GinkgoHelper()
	report := runOnce(noshow.Input{FS: ruleTree(content)})
	found := findingsOf(report, unmatchableRulePaths)
	Expect(keyFindings(report)).To(HaveLen(len(want)))
	Expect(found).To(HaveLen(len(want)))
	Expect(report.Facts.RulePaths).To(HaveLen(1))
	for i, finding := range found {
		Expect(finding.Severity).To(Equal(noshow.SeverityMedium))
		Expect(finding.Blocking).To(BeFalse())
		Expect(finding.Path).To(Equal(rulePath))
		Expect(finding.Problem).To(ContainSubstring(want[i].problem))
		Expect(finding.Subject.Text).To(Equal(want[i].subject))
		Expect(finding.Range).To(HaveValue(Equal(want[i].at)))
		Expect(finding.Evidence.Text).To(Equal(want[i].evidence))
		Expect(finding.Remediation).To(ContainSubstring(`"src/**"`))
		Expect(report.Facts.RulePaths[0].Values).To(ContainElement(finding.Subject))
	}
	Expect(report.Notices).To(BeEmpty())
	Expect(report.Complete).To(BeTrue())
	return found
}

const (
	listBrackets  = "the brackets of a list as part of the pattern"
	takenComment  = "the comment after this pattern as part of it"
	severalLines  = "lines as one pattern"
	curlyQuotes   = "a curly quote as part of the pattern"
	leadingDot    = "starts with ./"
	keptQuote     = "a quote as part of this pattern"
	parentFolder  = "goes up a folder with .."
	severalSpaced = "with a space between them as one pattern"
)

var _ = Describe("A rule with a pattern that matches none of the files it is meant for (consensus panel round 25, Q4)", func() {
	DescribeTable("gets one medium finding for each such pattern, sure of itself, and says that the rule never loads",
		func(content string, want ...unmatchable) {
			for _, finding := range expectUnmatchable(content, want...) {
				Expect(finding.RuleVersion).To(Equal(1))
				Expect(finding.Confidence).To(Equal(noshow.ConfidenceHigh))
				Expect(finding.Basis).To(Equal(noshow.BasisDeterministic))
				Expect(finding.Problem).To(HaveSuffix(neverLoads))
			}
		},
		Entry("a list in brackets with no quotes", rulePaths("[**/*.ts, **/*.tsx]"),
			unmatchable{listBrackets, "[**/*.ts", onLine(2, 8, 16), "[**/*.ts"}, unmatchable{listBrackets, "**/*.tsx]", onLine(2, 18, 27), "**/*.tsx]"}),
		Entry("a list of one", rulePaths("[**/*.ts]"), unmatchable{listBrackets, "[**/*.ts]", onLine(2, 8, 17), "[**/*.ts]"}),
		Entry("a list with a comment after it", rulePaths("[**/*.ts, **/*.tsx] # all"),
			unmatchable{listBrackets, "[**/*.ts", onLine(2, 8, 16), "[**/*.ts"}, unmatchable{listBrackets, "**/*.tsx] # all", onLine(2, 18, 33), "**/*.tsx] # all"}),
		Entry("a list with a class in it", rulePaths("[**/*.[jt]s]"), unmatchable{listBrackets, "[**/*.[jt]s]", onLine(2, 8, 20), "[**/*.[jt]s]"}),
		Entry("a list with quotes around one item only", rulePaths(`["*.js", **/*.ts]`),
			unmatchable{listBrackets, `["*.js"`, onLine(2, 8, 15), `["*.js"`}, unmatchable{listBrackets, "**/*.ts]", onLine(2, 17, 25), "**/*.ts]"}),
		Entry("a list left open", rulePaths("[**/*.ts"), unmatchable{listBrackets, "[**/*.ts", onLine(2, 8, 16), "[**/*.ts"}),
		Entry("a list with braces, at the first pattern they give", rulePaths("[**/*.{ts,tsx}]"), unmatchable{listBrackets, "[**/*.ts]", onLine(2, 8, 23), "[**/*.{ts,tsx}]"}),
		Entry("a list whose last pattern ends in /**", rulePaths("[**/src/**]"), unmatchable{listBrackets, "[**/src/**]", onLine(2, 8, 19), "[**/src/**]"}),
		Entry("a comment", rulePaths("**/*.ts # typescript"), unmatchable{takenComment, "**/*.ts # typescript", onLine(2, 8, 28), "**/*.ts # typescript"}),
		Entry("a comment after a tab", rulePaths("**/*.ts\t# typescript"), unmatchable{takenComment, "**/*.ts\t# typescript", onLine(2, 8, 28), "**/*.ts\t# typescript"}),
		Entry("a comment with no space in it", rulePaths("**/*.ts #typescript"), unmatchable{takenComment, "**/*.ts #typescript", onLine(2, 8, 27), "**/*.ts #typescript"}),
		Entry("an empty comment", rulePaths("**/*.ts #"), unmatchable{takenComment, "**/*.ts #", onLine(2, 8, 17), "**/*.ts #"}),
		Entry("a comment that YAML would leave out, in frontmatter that needs quotes elsewhere", "---\ndescription: Use when: x\npaths: src/** # all\n---\n",
			unmatchable{takenComment, "src/** # all", onLine(3, 8, 20), "src/** # all"}),
		Entry("a comment in a block", "---\npaths: |\n  src/*.ts # all\n---\n", unmatchable{takenComment, "src/*.ts # all", noshow.Range{StartLine: 2, StartColumn: 8, EndLine: 3, EndColumn: 17}, "|\n  src/*.ts # all"}),
		Entry("a comment in a folded block, before a comma", "---\npaths: >-\n  src/*.ts # all,\n  !a.ts\n---\n", unmatchable{takenComment, "src/*.ts # all", noshow.Range{StartLine: 2, StartColumn: 8, EndLine: 4, EndColumn: 8}, ">-\n  src/*.ts # all,\n  !a.ts"}),
		Entry("a pattern on each line of a block", "---\npaths: |\n  **/*.ts\n  **/*.tsx\n---\n",
			unmatchable{severalLines, "**/*.ts\n**/*.tsx", noshow.Range{StartLine: 2, StartColumn: 8, EndLine: 4, EndColumn: 11}, "|\n  **/*.ts\n  **/*.tsx"}),
		Entry("a line end written in quotes", rulePaths(`"a/**\nb/**"`), unmatchable{severalLines, "a/**\nb", onLine(2, 8, 20), `"a/**\nb/**"`}),
		Entry("curly quotes", rulePaths("“**/*.ts”"), unmatchable{curlyQuotes, "“**/*.ts”", onLine(2, 8, 21), "“**/*.ts”"}),
		Entry("curly quotes around a folder", rulePaths("“src/**”"), unmatchable{curlyQuotes, "“src/**”", onLine(2, 8, 20), "“src/**”"}),
		Entry("single curly quotes", rulePaths("‘**/*.ts’"), unmatchable{curlyQuotes, "‘**/*.ts’", onLine(2, 8, 21), "‘**/*.ts’"}),
		Entry("closing quotes on both sides", rulePaths("’src/**’"), unmatchable{curlyQuotes, "’src/**’", onLine(2, 8, 20), "’src/**’"}),
		Entry("curly quotes around two patterns", rulePaths("“**/*.ts, **/*.tsx”"),
			unmatchable{curlyQuotes, "“**/*.ts", onLine(2, 8, 18), "“**/*.ts"}, unmatchable{curlyQuotes, "**/*.tsx”", onLine(2, 20, 31), "**/*.tsx”"}),
		Entry("curly quotes around one name", rulePaths("“*.ts”"), unmatchable{curlyQuotes, "“*.ts”", onLine(2, 8, 18), "“*.ts”"}),
		Entry("curly quotes around two names", rulePaths("“*.ts, *.tsx”"), unmatchable{curlyQuotes, "“*.ts", onLine(2, 8, 15), "“*.ts"}, unmatchable{curlyQuotes, "*.tsx”", onLine(2, 17, 25), "*.tsx”"}),
		Entry("curly quotes in a list, with a comment after them", "---\npaths:\n  - “src/**” # all\n---\n", unmatchable{curlyQuotes, "“src/**”", onLine(3, 5, 17), "“src/**”"}),
		Entry("a leading ./", rulePaths("./src/**"), unmatchable{leadingDot, "./src", onLine(2, 8, 16), "./src/**"}),
		Entry("a leading ./ in quotes", rulePaths(`"./src/*.ts"`), unmatchable{leadingDot, "./src/*.ts", onLine(2, 9, 19), "./src/*.ts"}),
		Entry("a leading ./ in a list", "---\npaths:\n  - './src/**'\n  - ./lib/**\n---\n",
			unmatchable{leadingDot, "./src", onLine(3, 6, 14), "./src/**"}, unmatchable{leadingDot, "./lib", onLine(4, 5, 13), "./lib/**"}),
		Entry("a leading ./ before everything", rulePaths("./**"), unmatchable{leadingDot, ".", onLine(2, 8, 12), "./**"}),
		Entry("a leading ./ beside a pattern that only leaves files out", rulePaths(`"./src/**, !src/a.ts"`), unmatchable{leadingDot, "./src", onLine(2, 9, 17), "./src/**"}),
		Entry("a leading ./ in a text with an escape, so the whole text", rulePaths(`"./a\u0062/**"`), unmatchable{leadingDot, "./ab", onLine(2, 8, 22), `"./a\u0062/**"`}),
		Entry("a leading ../", rulePaths("../src/**"), unmatchable{parentFolder, "../src", onLine(2, 8, 17), "../src/**"}),
		Entry("a way up in the middle", rulePaths(`"src/../lib/*.ts"`), unmatchable{parentFolder, "src/../lib/*.ts", onLine(2, 9, 24), "src/../lib/*.ts"}),
		Entry("a way up at the end, and one after a slash", "---\npaths: [\"src/..\", \"/../a\", \"..\"]\n---\n",
			unmatchable{parentFolder, "src/..", onLine(2, 10, 16), "src/.."}, unmatchable{parentFolder, "/../a", onLine(2, 20, 25), "/../a"}, unmatchable{parentFolder, "..", onLine(2, 29, 31), ".."}),
		Entry("quotes around single patterns of a list in brackets", rulePaths(`["src/**", 'lib/**', **/*.ts]`),
			unmatchable{listBrackets, `["src/**"`, onLine(2, 8, 17), `["src/**"`}, unmatchable{keptQuote, `'lib/**'`, onLine(2, 19, 27), `'lib/**'`}, unmatchable{listBrackets, "**/*.ts]", onLine(2, 29, 37), "**/*.ts]"}),
		Entry("quotes in quotes", rulePaths(`'"src/**"'`), unmatchable{keptQuote, `"src/**"`, onLine(2, 9, 17), `"src/**"`}),
		Entry("quotes in a block", "---\npaths: |-\n  \"src/**\"\n---\n", unmatchable{keptQuote, `"src/**"`, noshow.Range{StartLine: 2, StartColumn: 8, EndLine: 3, EndColumn: 11}, "|-\n  \"src/**\""}),
		Entry("an exclusion without quotes in a list in brackets", rulePaths(`["src/**", !**/*.test.ts]`),
			unmatchable{listBrackets, `["src/**"`, onLine(2, 8, 17), `["src/**"`}, unmatchable{listBrackets, "!**/*.test.ts]", onLine(2, 19, 33), "!**/*.test.ts]"}),
		Entry("only an exclusion in a list in brackets", rulePaths(`[!**/*.test.ts]`), unmatchable{listBrackets, "[!**/*.test.ts]", onLine(2, 8, 23), "[!**/*.test.ts]"}),
		Entry("a comment that ends in a block before the next pattern", "---\npaths: |-\n  src/*.ts # a, b\n  lib/*.ts\n---\n",
			unmatchable{takenComment, "src/*.ts # a", noshow.Range{StartLine: 2, StartColumn: 8, EndLine: 4, EndColumn: 11}, "|-\n  src/*.ts # a, b\n  lib/*.ts"},
			unmatchable{severalLines, "b\nlib/*.ts", noshow.Range{StartLine: 2, StartColumn: 8, EndLine: 4, EndColumn: 11}, "|-\n  src/*.ts # a, b\n  lib/*.ts"}),
		Entry("a second pattern in a text with an escape, at the same place", rulePaths(`"!a\u0062/*.c, ./b, ./c"`),
			unmatchable{leadingDot, "./b", onLine(2, 8, 32), `"!a\u0062/*.c, ./b, ./c"`}, unmatchable{leadingDot, "./c", onLine(2, 8, 32), `"!a\u0062/*.c, ./b, ./c"`}),
		Entry("a leading ./, CRLF line ends", "---\r\npaths: ./src/**\r\n---\r\n", unmatchable{leadingDot, "./src", onLine(2, 8, 16), "./src/**"}),
		Entry("a leading ./ after a BOM", "\ufeff"+rulePaths("./src/**"), unmatchable{leadingDot, "./src", onLine(2, 8, 16), "./src/**"}),
	)

	DescribeTable("is less sure of patterns with only a space between them", func(content string, want ...unmatchable) {
		for _, finding := range expectUnmatchable(content, want...) {
			Expect(finding.Confidence).To(Equal(noshow.ConfidenceMedium))
			Expect(finding.Basis).To(Equal(noshow.BasisHeuristic))
			Expect(finding.Problem).To(HaveSuffix(neverLoads))
		}
	},
		Entry("no quotes", rulePaths("**/*.ts **/*.tsx"), unmatchable{severalSpaced, "**/*.ts **/*.tsx", onLine(2, 8, 24), "**/*.ts **/*.tsx"}),
		Entry("quotes", rulePaths(`"*.ts  *.tsx *.js"`), unmatchable{severalSpaced, "*.ts  *.tsx *.js", onLine(2, 9, 25), "*.ts  *.tsx *.js"}),
		Entry("folders at any depth", rulePaths(`"**/src **/lib"`), unmatchable{severalSpaced, "**/src **/lib", onLine(2, 9, 22), "**/src **/lib"}),
		Entry("a folded block", "---\npaths: >-\n  **/*.ts\n  **/*.js\n---\n",
			unmatchable{severalSpaced, "**/*.ts **/*.js", noshow.Range{StartLine: 2, StartColumn: 8, EndLine: 4, EndColumn: 10}, ">-\n  **/*.ts\n  **/*.js"}),
	)

	DescribeTable("says which pattern matches nothing, and that the others still count, when one of them does", func(content, subject string) {
		found := findingsOf(runOnce(noshow.Input{FS: ruleTree(content)}), unmatchableRulePaths)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Subject.Text).To(Equal(subject))
		Expect(found[0].Problem).NotTo(ContainSubstring("never loads"))
		Expect(found[0].Problem).To(HaveSuffix(stillLoads))
	},
		Entry("a leading ./ beside a good one", rulePaths(`"./src/**, **/*.js"`), "./src"),
		Entry("a leading ./ beside a good one, in a list", rulePaths(`["lib/**", "./src/**"]`), "./src"),
		Entry("quotes around the second of two patterns", rulePaths(`**/*.ts, "**/*.js"`), `"**/*.js"`),
		Entry("quotes around the second of two patterns that YAML reads", rulePaths(`src/**, 'lib/**'`), `'lib/**'`),
		Entry("a quote left at the end", rulePaths(`src/**, lib/**"`), `lib/**"`),
		Entry("a leading ../ beside a good one", rulePaths(`"../src/**, *.md"`), "../src"),
		Entry("a leading ./ beside a good one and an exclusion after it", rulePaths(`"./a/**, src/**, !src/a.ts"`), "./a"),
		Entry("a comment beside a good pattern before it", rulePaths("*.md, **/*.ts # all, x"), "**/*.ts # all"),
		Entry("a comment beside a good one in the next item", "---\npaths:\n  - |-\n    src/*.ts # a, b\n  - lib/*.ts\n---\n", "src/*.ts # a"),
		Entry("a list in brackets whose first pattern is a folder and a star, which the bracket does not break", rulePaths("[src/*, **/*.md]"), "**/*.md]"),
		Entry("the same, with a folder in it", rulePaths("[/src/ui/*/**, **/*.md]"), "**/*.md]"),
		Entry("the same, with a space before it", rulePaths("[ .github/*, **/*.md]"), "**/*.md]"),
		Entry("the same, with a dash first", rulePaths("[-x/*, **/*.md]"), "**/*.md]"),
		Entry("the same, with the start of a name", rulePaths("[src/a*, **/*.md]"), "**/*.md]"),
		Entry("the same, with a dash in a folder further down", rulePaths("[lib/a-b/*, **/*.md]"), "**/*.md]"),
		Entry("a list in brackets whose first pattern is for every file", rulePaths("[**, *.ts]"), "*.ts]"),
		Entry("a leading ./ in braces", rulePaths(`"{./src,lib}/**"`), "./src"),
		Entry("a list left open before a good one", rulePaths("[**/*.ts, *.js"), "[**/*.ts"),
		Entry("a list in brackets whose first pattern starts with a class", rulePaths("[[Rr]eadme.md, **/*.ts]"), "**/*.ts]"),
		Entry("a leading ./ beside **", rulePaths(`"./src/**, **"`), "./src"),
	)

	DescribeTable("does not say never, where the bracket or the text of a comment can bring the rule in for a few files", func(value, effect string, subjects ...string) {
		found := findingsOf(runOnce(noshow.Input{FS: ruleTree(rulePaths(value))}), unmatchableRulePaths)

		var got []string
		for _, finding := range found {
			got = append(got, finding.Subject.Text)
			Expect(finding.Problem).To(HaveSuffix(loadsForFew))
		}
		Expect(got).To(Equal(subjects))
		Expect(found[0].Problem).To(ContainSubstring(effect))
	},
		Entry("a folder before the star", "[tests/*.py, **/conftest.py]", matchesFew, "[tests/*.py", "**/conftest.py]"),
		Entry("a folder and a question mark", "[src/?/**, *.md]", matchesFew, "[src/?", "*.md]"),
		Entry("a folder with a dash in its name", "[data-model/*, *.md]", matchesFew, "[data-model/*", "*.md]"),
		Entry("a dash before the star", "[src-*, *.md]", matchesFew, "[src-*", "*.md]"),
		Entry("a dash that makes no range", "[src/x-/*, *.md]", matchesFew, "[src/x-/*", "*.md]"),
		Entry("a comma in the comment", "**/*.ts # TypeScript, React", matchesNone, "**/*.ts # TypeScript"),
		Entry("a comma in the comment, and a pattern after it that could not match", "**/*.ts # all, ./a", matchesNone, "**/*.ts # all"),
	)

	It("says nothing of the good pattern in the middle of a list in brackets", func() {
		found := expectUnmatchable(rulePaths("[**/*.ts, **/*.js, **/*.tsx]"), unmatchable{listBrackets, "[**/*.ts", onLine(2, 8, 16), "[**/*.ts"},
			unmatchable{listBrackets, "**/*.tsx]", onLine(2, 27, 36), "**/*.tsx]"})

		Expect(found[0].Problem).To(HaveSuffix("The rule still loads for its other patterns."))
	})

	DescribeTable("gets none for a pattern that works in Claude Code", func(value string) {
		report := runOnce(noshow.Input{FS: ruleTree(rulePaths(value))})

		expectNoFindings(report)
		Expect(report.Facts.RulePaths).To(HaveLen(1))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a class first", "[Rr]eadme.md"), Entry("a class at both ends", "[Rr]eadme.[Mm][Dd]"), Entry("a class of a range", "[a-z]*/*.[jt]s"),
		Entry("a class of everything else", "[!a]*.ts"), Entry("a folder in brackets", "[locale]/**/*.tsx"), Entry("a class with a closing bracket", `"[]a]*"`),
		Entry("a class with an opening bracket, no list", "[[]*].md"), Entry("a class in quotes, alone", `"[ab]"`),
		Entry("a list YAML takes", "[src/**, lib/**]"), Entry("a list in quotes", `["**/*.ts", "**/*.tsx"]`),
		Entry("a # in a name", "src/c#/**"), Entry("a folder with a # after a space", "**/Sprint #4/*.md"), Entry("the same, at the end", "**/Sprint #4"),
		Entry("a folder with a # and a word", "**/Team #blue/*.md"), Entry("the same, first in its path", "*.ts, Team #blue/**"), Entry("a # first", "**/*.ts, #a/**"),
		Entry("the same, in quotes", `"docs/Sprint #4/**"`), Entry("a # and a space, in quotes", `"docs/C # notes/**"`), Entry("a comment after quotes", `"**/*.ts" # all`),
		Entry("a comment YAML leaves out", "src/** # all"), Entry("a block of one line", "|\n  src/**"), Entry("a block with commas", "|\n  **/*.ts,\n  **/*.tsx"),
		Entry("a block with lines in braces", "|\n  **/*.{ts,\n  tsx}"), Entry("a folded block with commas", ">\n  **/*.ts,\n  **/*.tsx"),
		Entry("an apostrophe at the end of a folder", "docs/Users’/**"), Entry("an apostrophe at the end", "docs/Users’"), Entry("curly quotes inside", "docs/the “old” one/**"),
		Entry("curly quotes around a folder's whole name", "docs/“Draft”"), Entry("the same, first", `"“Draft”/**"`), Entry("the same, at the end of a name", "docs/old ‘Draft’"),
		Entry("a straight apostrophe at the end", "docs/Users'"), Entry("a straight quote inside", `docs/5" disks/**`), Entry("two dots in a name", "src/..x/**"),
		Entry("a # and a digit in a name with a star", "**/*Sprint #4*.md"), Entry("a name with a space, at any depth", "**/Screenshot *.png"), Entry("the same, in quotes", `"**/draft *.md"`),
		Entry("any name with a space, at any depth", `"**/* *.md"`), Entry("a dot before the space", `"*. *.md"`), Entry("a dot before the space, at any depth", `"**/*. *.md"`),
		Entry("a leading .", ".github/**"), Entry("a ./ in the middle", "src/./*.ts"), Entry("a backslash", `"src\\[id]/**"`),
		Entry("a leading slash", "/src/**"), Entry("a space in a name", `"docs/my notes/*.md"`), Entry("a space in names", `"* *.md"`), Entry("a space in names at any depth", `"** *.md"`),
		Entry("a word and a star", `"*draft *.md"`), Entry("a space before a folder", "**/my src/**"), Entry("only files left out", `"!./src/**"`),
		Entry("a way up in what is left out", `"src/**, !src/../lib/**"`), Entry("a way up first in what is left out", `"src/**, !../lib/**"`),
	)

	It("takes a comment for part of a pattern only where Claude Code put the quotes, not where an alias names a text in quotes", func() {
		expectNoFindings(runOnce(noshow.Input{FS: ruleTree("---\nx: &a \"src/* # a/**\"\npaths: *a\n---\n")}))
	})

	It("gives two bad patterns that are written alike a fingerprint each", func() {
		found := findingsOf(runOnce(noshow.Input{FS: ruleTree(rulePaths(`"./a/**, ./a/**"`))}), unmatchableRulePaths)

		Expect(found).To(HaveLen(2))
		Expect(found[0].Fingerprint).NotTo(Equal(found[1].Fingerprint))
		Expect(found[0].ID).NotTo(Equal(found[1].ID))
	})

	It("reads the rule once for all paths that lead to it, and lists the others beside each finding", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{
			"shared/r.md": file(rulePaths("./a/**, ./b/**")), ".claude/rules/a.md": link("../../shared/r.md"), ".claude/rules/b.md": link("../../shared/r.md"),
		}})

		found := findingsOf(report, unmatchableRulePaths)
		Expect(found).To(HaveLen(2))
		for i, at := range []noshow.Range{onLine(2, 8, 14), onLine(2, 16, 22)} {
			Expect(found[i].Path).To(Equal(".claude/rules/a.md"))
			Expect(found[i].RelatedLocations).To(Equal([]noshow.Location{{Path: ".claude/rules/b.md", Range: &at}}))
		}
	})

	It("gives none for a rule that claudeMdExcludes leaves out, nor for a file that is no rule", func() {
		content := file(rulePaths("./a/**"))
		for _, tree := range []fstest.MapFS{
			{".claude/settings.json": file(`{"claudeMdExcludes": ["**/rules/**"]}`), rulePath: content},
			{"CLAUDE.md": content}, {".claude/skills/x/SKILL.md": content}, {".github/instructions/a.instructions.md": content},
		} {
			Expect(findingsOf(runOnce(noshow.Input{FS: tree}), unmatchableRulePaths)).To(BeEmpty())
		}
	})

	When("there are many bad patterns", func() {
		many := func(n int) string {
			return rulePaths(`"` + strings.TrimSuffix(strings.Repeat("./a/**,", n), ",") + `"`)
		}

		It("keeps the first 100 of one file and says how many it left out", func() {
			report := runOnce(noshow.Input{FS: ruleTree(many(130))})

			Expect(findingsOf(report, unmatchableRulePaths)).To(HaveLen(100))
			Expect(report.Notices).To(ConsistOf(notice(noshow.NoticeLimitReached, ".", true,
				noshow.NoticeDetail{Limit: "max_findings_per_rule", Value: 1000, RuleID: unmatchableRulePaths, Count: 30})))
		})

		It("keeps no more than max_findings_per_rule in all, in path order", func() {
			tree := fstest.MapFS{}
			for i := range 3 {
				tree[fmt.Sprintf(".claude/rules/%d.md", i)] = file(many(2))
			}
			report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFindingsPerRule: 3}})

			found := findingsOf(report, unmatchableRulePaths)
			Expect(found).To(HaveLen(3))
			Expect(found[2].Path).To(Equal(".claude/rules/1.md"))
			Expect(report.Notices).To(ConsistOf(notice(noshow.NoticeLimitReached, ".", true,
				noshow.NoticeDetail{Limit: "max_findings_per_rule", Value: 3, RuleID: unmatchableRulePaths, Count: 3})))
		})

		It("still knows whether a good pattern comes after the first 100", func() {
			content := strings.Replace(many(130), `/**"`, `/**,src/**"`, 1)

			Expect(findingsOf(runOnce(noshow.Input{FS: ruleTree(content)}), unmatchableRulePaths)[0].Problem).To(HaveSuffix("The rule still loads for its other patterns."))
		})
	})
})
