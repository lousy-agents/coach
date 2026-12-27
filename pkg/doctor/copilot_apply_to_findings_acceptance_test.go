package doctor_test

import (
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	unreadApplyTo    = "doctor/unread-copilot-apply-to"
	ambiguousApplyTo = "doctor/ambiguous-copilot-apply-to"
)

// keyFindings returns the findings about a key that says which files a file is for.
func keyFindings(report doctor.Report) []doctor.Finding {
	return slices.Concat(findingsOf(report, unreadRulePaths), findingsOf(report, unmatchableRulePaths), findingsOf(report, unreadApplyTo), findingsOf(report, ambiguousApplyTo))
}

func expectApplyToFinding(content, rule, problem string, at doctor.Range, evidence string) doctor.Finding {
	GinkgoHelper()
	report := runOnce(doctor.Input{FS: instructionTree(content)})

	found := findingsOf(report, rule)
	Expect(keyFindings(report)).To(HaveLen(1), "one finding for one file")
	Expect(found).To(HaveLen(1))
	Expect(found[0].Severity).To(Equal(doctor.SeverityMedium))
	Expect(found[0].Blocking).To(BeFalse())
	Expect(found[0].Path).To(Equal(instructionPath))
	Expect(found[0].Range).To(HaveValue(Equal(at)))
	Expect(found[0].Subject.Text).To(Equal("applyTo"))
	Expect(found[0].Evidence.Text).To(Equal(evidence))
	Expect(found[0].Problem).To(ContainSubstring(problem))
	expectNotices(report)
	return found[0]
}

func onLine(line, start, end int) doctor.Range {
	return doctor.Range{StartLine: line, EndLine: line, StartColumn: start, EndColumn: end}
}

var _ = Describe("An applyTo that VS Code does not read, so that no file brings the instructions in (consensus panel round 22, Q1.7)", func() {
	DescribeTable("gets one medium finding that does not block",
		func(content, problem string, at doctor.Range, evidence string) {
			finding := expectApplyToFinding(content, unreadApplyTo, problem, at, evidence)

			Expect(finding.Confidence).To(Equal(doctor.ConfidenceHigh))
			Expect(finding.Basis).To(Equal(doctor.BasisDeterministic))
			Expect(finding.Problem).To(ContainSubstring("no file you work on in VS Code brings these instructions in"))
			Expect(finding.Remediation).To(ContainSubstring(`applyTo: "`))
		},
		Entry("a list", "---\napplyTo:\n  - \"**/*.ts\"\n---\n", "a list", onLine(2, 1, 9), "applyTo:"),
		Entry("a flow list", "---\nname: x\napplyTo: [\"a\", \"b\"]\n---\n", "a list", onLine(3, 1, 20), `applyTo: ["a", "b"]`),
		Entry("a class of characters with no quotes", "---\napplyTo: [ab]/*.ts\n---\n", "a list", onLine(2, 1, 19), "applyTo: [ab]/*.ts"),
		Entry("braces first, with no quotes", "---\napplyTo: {a,b}/*.ts\n---\n", "a mapping", onLine(2, 1, 20), "applyTo: {a,b}/*.ts"),
		Entry("a list before a second applyTo", "---\napplyTo: [a]\napplyTo: \"b\"\n---\n", "a list", onLine(2, 1, 13), "applyTo: [a]"),
		Entry("no space after the colon", "---\napplyTo:src/**\n---\n", "finds no applyTo", onLine(2, 1, 15), "applyTo:src/**"),
		Entry("quotes left open above it", "---\ndescription: \"abc\napplyTo: \"a\"\n---\n", "finds no applyTo", onLine(3, 1, 13), `applyTo: "a"`),
		Entry("a merge key that gives it", "---\n<<: {applyTo: \"a\"}\n---\n", "finds no applyTo", onLine(2, 6, 19), `applyTo: "a"}`),
		Entry("a complex key", "---\n? applyTo\n: \"a\"\n---\n", "finds no applyTo", onLine(2, 3, 10), "applyTo"),
	)

	DescribeTable("says to quote a value above it that keeps VS Code from seeing it (review of PR 1474, M4)", func(above string) {
		finding := expectApplyToFinding("---\n"+above+"\napplyTo: \"a\"\n---\n", unreadApplyTo, "finds no applyTo", onLine(3, 1, 13), `applyTo: "a"`)

		Expect(finding.Remediation).To(ContainSubstring("put any value above it that starts with a quote, [ or { in quotes as a whole"))
	},
		Entry("a bracket with text behind it", "description: [WIP] rules"), Entry("quotes with text behind them", `description: "Strict" mode`),
		Entry("braces with text behind them", "description: {name} rules"),
	)

	DescribeTable("gets none when nothing says which files it is for", func(content string) {
		Expect(keyFindings(runOnce(doctor.Input{FS: instructionTree(content)}))).To(BeEmpty())
	},
		Entry("no frontmatter", "Use tabs.\n"),
		Entry("no applyTo", "---\ndescription: x\n---\n"),
		Entry("no value", "---\napplyTo:\n---\n"),
		Entry("empty quotes", "---\napplyTo: \"\"\n---\n"),
		Entry("applyTo in another key's mapping", "---\nmetadata:\n  applyTo: a\n---\n"),
		Entry("another case", "---\napplyto: a\n---\n"),
		Entry("no value, in frontmatter that is not YAML", "---\napplyTo:\ndescription: Use when: x\n---\n"),
		Entry("its name in another value, with no closing line", "---\ndescription: the applyTo key\n"),
		Entry("its name alone at the end of the file", "---\napplyTo"),
	)
})

var _ = Describe("An applyTo that VS Code reads and other tools may not read the same way (consensus panel round 22, Q1.7)", func() {
	DescribeTable("gets one medium finding that does not block, and is recorded as VS Code reads it",
		func(content, problem string, at doctor.Range, evidence, value string) {
			finding := expectApplyToFinding(content, ambiguousApplyTo, problem, at, evidence)

			Expect(finding.Confidence).To(Equal(doctor.ConfidenceMedium))
			Expect(finding.Basis).To(Equal(doctor.BasisHeuristic))
			Expect(finding.Remediation).NotTo(BeEmpty())
			Expect(runOnce(doctor.Input{FS: instructionTree(content)}).Facts.ApplyTo).To(Equal(patterns(instructionPath, value)))
		},
		Entry("a star first, and a colon and a space in another value", "---\ndescription: Use when: x\napplyTo: **/*.ts\n---\n", "but the frontmatter is not valid YAML", onLine(3, 1, 17), "applyTo: **/*.ts", "**/*.ts"),
		Entry("a star first, and another key twice", "---\nname: a\nname: b\napplyTo: *.ts\n---\n", "but the frontmatter is not valid YAML", onLine(4, 1, 14), "applyTo: *.ts", "*.ts"),
		Entry("a star first, away from the margin", "---\n  applyTo: **/*.ts\n---\n", "but the frontmatter is not valid YAML", onLine(2, 3, 19), "applyTo: **/*.ts", "**/*.ts"),
		Entry("a star first, in a value over two lines", "---\napplyTo: **/*.ts,\n  **/*.js\n---\n", "but the frontmatter is not valid YAML", onLine(2, 1, 18), "applyTo: **/*.ts,", "**/*.ts, **/*.js"),
		Entry("a star first, on the line below the key", "---\napplyTo:\n  **/*.ts\n---\n", "but the frontmatter is not valid YAML", onLine(2, 1, 9), "applyTo:", "**/*.ts"),
		Entry("an @ first", "---\napplyTo: @app/**\n---\n", "but the frontmatter is not valid YAML", onLine(2, 1, 17), "applyTo: @app/**", "@app/**"),
		Entry("a colon and a space in another value", "---\ndescription: Use when: x\napplyTo: \"a\"\n---\n", "but the frontmatter is not valid YAML", onLine(3, 1, 13), `applyTo: "a"`, "a"),
		Entry("applyTo twice", "---\napplyTo: \"a\"\napplyTo: \"b\"\n---\n", "but the frontmatter is not valid YAML", onLine(2, 1, 13), `applyTo: "a"`, "a"),
		Entry("another key twice", "---\nname: a\nname: b\napplyTo: \"c\"\n---\n", "but the frontmatter is not valid YAML", onLine(4, 1, 13), `applyTo: "c"`, "c"),
		Entry("text after the quotes", "---\napplyTo: \"a\", \"b\"\n---\n", "reads only the text in the first quotes", onLine(2, 1, 18), `applyTo: "a", "b"`, "a"),
		Entry("text after single quotes, with a comment", "---\n  applyTo: 'a' b # c\n---\n", "reads only the text in the first quotes", onLine(2, 3, 21), "applyTo: 'a' b # c", "a"),
		Entry("text after the quotes, below another key", "---\nname: x\napplyTo: \"a\" b\n---\n", "reads only the text in the first quotes", onLine(3, 1, 15), `applyTo: "a" b`, "a"),
		Entry("text after the quotes, CR line ends", "---\rname: x\rapplyTo: \"a\" b\r---\r", "reads only the text in the first quotes", onLine(1, 13, 27), `applyTo: "a" b`, "a"),
		Entry("a comment after the quotes, and a mistake in another line", "---\napplyTo: \"a\" # c\nx: *.js\n---\n", "but the frontmatter is not valid YAML", onLine(2, 1, 17), `applyTo: "a" # c`, "a"),
		Entry("a tab and a comment after the quotes, and a mistake in another line", "---\napplyTo: \"a\"\t# c\nx: *.js\n---\n", "but the frontmatter is not valid YAML", onLine(2, 1, 17), "applyTo: \"a\"\t# c", "a"),
		Entry("a literal block, and a mistake in the line below it", "---\napplyTo: |-\n  a\nx: *.js\n---\n", "but the frontmatter is not valid YAML", onLine(2, 1, 12), "applyTo: |-", "a"),
		Entry("a comment right after the quotes", "---\napplyTo: \"a\"#b\n---\n", "but the frontmatter is not valid YAML", onLine(2, 1, 15), `applyTo: "a"#b`, "a"),
		Entry("quotes in braces that are not valid YAML", "---\n{applyTo: \"a\", x: *.js}\n---\n", "but the frontmatter is not valid YAML", onLine(2, 2, 24), `applyTo: "a", x: *.js}`, "a"),
		Entry("an anchor", "---\napplyTo: &a \"b\"\n---\n", "a different value", onLine(2, 1, 16), `applyTo: &a "b"`, `&a "b"`),
		Entry("an alias", "---\nx: &a \"b\"\napplyTo: *a\n---\n", "a different value", onLine(3, 1, 12), "applyTo: *a", "*a"),
		Entry("a tag", "---\napplyTo: !!str a\n---\n", "a different value", onLine(2, 1, 17), "applyTo: !!str a", "!!str a"),
		Entry("null", "---\napplyTo: null\n---\n", "a different value", onLine(2, 1, 14), "applyTo: null", "null"),
		Entry("a number", "---\napplyTo: 5\n---\n", "a different value", onLine(2, 1, 11), "applyTo: 5", "5"),
		Entry("an escape VS Code does not know", "---\napplyTo: \"a\\Nb\"\n---\n", "a different value", onLine(2, 1, 16), `applyTo: "a\Nb"`, `a\Nb`),
		Entry("no closing line", "---\napplyTo: \"a\"\n\n# Body\n", "no closing", onLine(2, 1, 13), `applyTo: "a"`, "a"),
		Entry("no closing line, and no end of its own line", "---\napplyTo: \"a\"", "no closing", onLine(2, 1, 13), `applyTo: "a"`, "a"),
	)

	DescribeTable("gets one of low severity when nothing but a pattern that starts with a star and has no quotes is wrong (consensus panel round 25, Q6)",
		func(content string, at doctor.Range, evidence, value string) {
			report := runOnce(doctor.Input{FS: instructionTree(content)})

			found := findingsOf(report, ambiguousApplyTo)
			Expect(keyFindings(report)).To(HaveLen(1))
			Expect(found).To(HaveLen(1))
			Expect(found[0].RuleVersion).To(Equal(2))
			Expect(found[0].Severity).To(Equal(doctor.SeverityLow))
			Expect(found[0].Blocking).To(BeFalse())
			Expect(found[0].Confidence).To(Equal(doctor.ConfidenceMedium))
			Expect(found[0].Basis).To(Equal(doctor.BasisHeuristic))
			Expect(found[0].Range).To(HaveValue(Equal(at)))
			Expect(found[0].Evidence.Text).To(Equal(evidence))
			Expect(found[0].Problem).To(ContainSubstring("VS Code and Copilot CLI 1.0.63 read it; GitHub.com's reader is not known."))
			Expect(found[0].Remediation).To(ContainSubstring(`applyTo: "**/*.ts"`))
			Expect(report.Facts.ApplyTo).To(Equal(patterns(instructionPath, value)))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("one pattern", "---\napplyTo: **/*.ts\n---\n", onLine(2, 1, 17), "applyTo: **/*.ts", "**/*.ts"),
		Entry("two patterns, below another key", "---\ndescription: x\napplyTo: **/*.ts, **/*.tsx\n---\n", onLine(3, 1, 27), "applyTo: **/*.ts, **/*.tsx", "**/*.ts, **/*.tsx"),
		Entry("every file, CRLF line ends", "---\r\napplyTo: **\r\n---\r\n", onLine(2, 1, 12), "applyTo: **", "**"),
		Entry("a comment after it", "---\napplyTo: *.ts # all\n---\n", onLine(2, 1, 20), "applyTo: *.ts # all", "*.ts"),
		Entry("a quote and a backslash in it", "---\napplyTo: *\"\\d\n---\n", onLine(2, 1, 14), "applyTo: *\"\\d", "*\"\\d"),
	)

	DescribeTable("says what else may be wrong when its own line is right (review of PR 1474, M4)", func(above string) {
		finding := expectApplyToFinding("---\n"+above+"\napplyTo: \"a\"\n---\n", ambiguousApplyTo, "but the frontmatter is not valid YAML", onLine(3, 1, 13), `applyTo: "a"`)

		Expect(finding.Remediation).To(ContainSubstring("If this line is right already, the mistake is in another line"))
		Expect(finding.Remediation).To(ContainSubstring("a backslash in double quotes is written twice"))
	},
		Entry("a star first in another value", "x: **/*.js"), Entry("a backslash in another value", `x: "\d"`),
	)

	It("says that VS Code drops the patterns after the first quotes (review of PR 1474, low 8)", func() {
		finding := expectApplyToFinding("---\napplyTo: \"**/*.ts\", \"**/*.js\"\n---\n", ambiguousApplyTo, "drops the rest", onLine(2, 1, 30), `applyTo: "**/*.ts", "**/*.js"`)

		Expect(finding.Remediation).To(ContainSubstring("one text in double quotes, with commas between them"))
	})

	DescribeTable("gets none when a YAML parser reads the same text", func(content, value string) {
		report := runOnce(doctor.Input{FS: instructionTree(content)})

		Expect(keyFindings(report)).To(BeEmpty())
		Expect(report.Facts.ApplyTo).To(Equal(patterns(instructionPath, value)))
	},
		Entry("quotes", "---\napplyTo: \"**/*.ts\"\n---\n", "**/*.ts"),
		Entry("no quotes, and no need of them", "---\napplyTo: src/**/*.{ts,tsx} # all\n---\n", "src/**/*.{ts,tsx}"),
		Entry("a literal block", "---\napplyTo: |\n  a\n  b\n---\n", "a\nb\n"),
		Entry("a folded block", "---\napplyTo: >-\n  a,\n  b\n---\n", "a, b"),
		Entry("a value on the next line", "---\napplyTo:\n  a\n---\n", "a"),
		Entry("lists nested deeper than doctor reads", "---\nx: "+strings.Repeat("[", 17)+strings.Repeat("]", 17)+"\napplyTo: \"a\"\n---\n", "a"),
		Entry("two keys that are lists", "---\napplyTo: \"a\"\n[a]: 1\n[b]: 2\n---\n", "a"),
		Entry("a character that keeps doctor from reading YAML", "---\nx: \U0010f701\napplyTo: \"a\"\n---\n", "a"),
		Entry("CRLF line ends", "---\r\napplyTo: \"a\"\r\n---\r\n", "a"),
		Entry("bytes that are not UTF-8", "---\napplyTo: \"a\xff\xe2\x82b\"\n---\n", "a\ufffd\ufffd\ufffdb"),
		Entry("a line separator in another value", "---\ndescription: a\u2028b\napplyTo: \"a\"\n---\n", "a"),
	)

	It("gives neither finding for a file that Copilot does not read applyTo in", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			"AGENTS.md": file("---\napplyTo: **/*.ts\n---\n"), ".github/copilot-instructions.md": file("---\napplyTo: [a]\n---\n"),
			".claude/skills/x/SKILL.md": file("---\napplyTo: [a]\n---\n"),
		}})

		Expect(keyFindings(report)).To(BeEmpty())
		Expect(report.Facts.ApplyTo).To(BeEmpty())
	})

	It("gives one finding for a file that several links lead to", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			"shared/ts.md": file("---\napplyTo: **/*.ts\n---\n"), ".github/instructions/a.instructions.md": link("../../shared/ts.md"),
			".github/instructions/b.instructions.md": link("../../shared/ts.md"),
		}})

		found := findingsOf(report, ambiguousApplyTo)
		Expect(found).To(HaveLen(1))
		Expect(found[0].RelatedLocations).To(HaveLen(1))
		Expect(report.Facts.ApplyTo).To(HaveLen(2))
	})

	It("reads a file that is both a rule and an instruction file as each agent does", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			"shared/ts.md": file("---\npaths: src/**\napplyTo: **/*.ts\n---\n"), ".github/instructions/a.instructions.md": link("../../shared/ts.md"),
			".claude/rules/a.md": link("../../shared/ts.md"),
		}})

		Expect(report.Facts.ApplyTo).To(Equal(patterns(".github/instructions/a.instructions.md", "**/*.ts")))
		Expect(report.Facts.RulePaths).To(Equal(patterns(".claude/rules/a.md", "src")))
	})
})
