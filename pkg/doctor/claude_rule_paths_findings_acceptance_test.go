package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const unreadRulePaths = "doctor/unread-claude-rule-paths"

// tooLongRule is a rule whose frontmatter holds length characters, paths among them.
func tooLongRule(length int) string {
	keys := "paths: src/**\n"
	return "---\n" + keys + "# " + strings.Repeat("a", length-len(keys)-len("# \n")) + "\n---\n"
}

var _ = Describe("A rule whose paths Claude Code does not use, so that it loads for every file (consensus panel round 22, Q1.7)", func() {
	DescribeTable("gets one medium finding that does not block, and leaves the run complete",
		func(content, problem string, at doctor.Range, evidence string) {
			report := runOnce(doctor.Input{FS: ruleTree(content)})

			Expect(report.Facts.RulePaths).To(BeEmpty())
			Expect(report.Findings).To(HaveLen(1))
			finding := report.Findings[0]
			Expect(finding.RuleID).To(Equal(unreadRulePaths))
			Expect(finding.RuleVersion).To(Equal(1))
			Expect(finding.Severity).To(Equal(doctor.SeverityMedium))
			Expect(finding.Blocking).To(BeFalse())
			Expect(finding.Confidence).To(Equal(doctor.ConfidenceHigh))
			Expect(finding.Basis).To(Equal(doctor.BasisDeterministic))
			Expect(finding.Path).To(Equal(rulePath))
			Expect(finding.Range).To(HaveValue(Equal(at)))
			Expect(finding.Subject.Text).To(Equal("paths"))
			Expect(finding.Evidence.Text).To(Equal(evidence))
			Expect(finding.Problem).To(ContainSubstring(problem))
			Expect(finding.Problem).To(ContainSubstring("loads the rule for every file"))
			Expect(finding.Remediation).NotTo(BeEmpty())
			Expect(report.Notices).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		},
		Entry("a list item that starts with a star, with no quotes", "---\npaths:\n  - **/*.js\n---\n", "cannot parse", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 7}, "paths:"),
		Entry("quotes left open", "---\npaths: \"a.js\n---\n", "cannot parse", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 13}, `paths: "a.js`),
		Entry("another key that no YAML parser takes", "---\nx:\n  - \"a\" b\npaths: src/**\n---\n", "cannot parse", doctor.Range{StartLine: 4, EndLine: 4, StartColumn: 1, EndColumn: 14}, "paths: src/**"),
		Entry("keys at two indents, the paths the deeper, after a BOM", "\ufeff---\nx: a\n  paths: b\n---\n", "cannot parse", doctor.Range{StartLine: 3, EndLine: 3, StartColumn: 3, EndColumn: 11}, "paths: b"),
		Entry("a flow list whose next line is at the margin", "---\npaths: [\"a.js\",\n\"b.js\"]\n---\n", "cannot parse", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 16}, `paths: ["a.js",`),
		Entry("a list item before it, CRLF line ends", "---\r\n- a\r\npaths: b\r\n---\r\n", "cannot parse", doctor.Range{StartLine: 3, EndLine: 3, StartColumn: 1, EndColumn: 9}, "paths: b"),
		Entry("a list of keys", "---\n- paths: a.js\n---\n", "not one set of YAML keys", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 3, EndColumn: 14}, "paths: a.js"),
		Entry("no space after the colon", "---\npaths:a.js\n---\n", "not one set of YAML keys", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 11}, "paths:a.js"),
		Entry("two documents", "---\nx: a\n...\npaths: a.js\n---\n", "not one set of YAML keys", doctor.Range{StartLine: 4, EndLine: 4, StartColumn: 1, EndColumn: 12}, "paths: a.js"),
		Entry("a number", "---\npaths: 5\n---\n", "holds no text", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 9}, "paths: 5"),
		Entry("braces with no quotes, which are a mapping", "---\npaths: {src}\n---\n", "holds no text", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 13}, "paths: {src}"),
		Entry("a list of numbers", "---\npaths: [1, 2]\n---\n", "holds no text", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 14}, "paths: [1, 2]"),
		Entry("a number, below a text that names the key", "---\nx: all paths\npaths: 5\n---\n", "holds no text", doctor.Range{StartLine: 3, EndLine: 3, StartColumn: 1, EndColumn: 9}, "paths: 5"),
		Entry("a tab before the colon", "---\nx:\n  - \"a\" b\npaths\t: c\n---\n", "cannot parse", doctor.Range{StartLine: 4, EndLine: 4, StartColumn: 1, EndColumn: 10}, "paths\t: c"),
		Entry("a complex key, CRLF line ends", "---\r\nx:\r\n  - \"a\" b\r\n? paths\r\n: c\r\n---\r\n", "cannot parse", doctor.Range{StartLine: 4, EndLine: 4, StartColumn: 3, EndColumn: 8}, "paths"),
		Entry("a list of empty items", "---\npaths: [~, null]\n---\n", "only empty items", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 17}, "paths: [~, null]"),
		Entry("a key after a comma", "---\n{x: \"a\" b, 'paths' : c}\n---\n", "cannot parse", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 12, EndColumn: 24}, "'paths' : c}"),
		Entry("a complex key", "---\nx:\n  - \"a\" b\n? paths\n: c\n---\n", "cannot parse", doctor.Range{StartLine: 4, EndLine: 4, StartColumn: 3, EndColumn: 8}, "paths"),
		Entry("an anchor before the key", "---\n&k paths: 5\n---\n", "holds no text", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 4, EndColumn: 12}, "paths: 5"),
		Entry("an escape in the key, so its first line", "---\nx: a\n\"p\\u0061ths\": 5\n---\n", "holds no text", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 5}, "x: a"),
		Entry("a list of keys below it, the key in quotes", "---\n\"paths\":\n  - a: b\n---\n", "holds no text", doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 9}, `"paths":`),
	)

	DescribeTable("says what may be wrong, the patterns apart (review of PR 1474, M4)", func(content string) {
		found := findingsOf(runOnce(doctor.Input{FS: ruleTree(content)}), unreadRulePaths)

		Expect(found).To(HaveLen(1))
		for _, advice := range []string{`"src/**,lib/**"`, "If paths is right already, the mistake is in another key", "a --- inside the frontmatter ends it early"} {
			Expect(found[0].Remediation).To(ContainSubstring(advice))
		}
	},
		Entry("two texts in quotes, which are no list", "---\npaths: \"src/**\", \"lib/**\"\n---\n"), Entry("another key", "---\ntags:\n  - @x\npaths: \"src/**\"\n---\n"),
		Entry("dashes in quotes", "---\npaths: \"src/**\"\nx: \"a --- b\"\n---\n"),
	)

	It("gets one when its frontmatter is longer than Claude Code reads", func() {
		report := runOnce(doctor.Input{FS: ruleTree(tooLongRule(65537))})

		Expect(report.Facts.RulePaths).To(BeEmpty())
		Expect(findingsOf(report, unreadRulePaths)).To(HaveLen(1))
		Expect(findingsOf(report, unreadRulePaths)[0].Problem).To(ContainSubstring("65,536 characters"))
		Expect(report.Complete).To(BeTrue())
	})

	It("counts that length in UTF-16 units, as Claude Code does", func() {
		wide := "---\npaths: src/**\n# " + strings.Repeat("é", 40000) + "\n---\n"
		wider := "---\npaths: src/**\n# " + strings.Repeat("😀", 33000) + "\n---\n"

		Expect(runOnce(doctor.Input{FS: ruleTree(tooLongRule(65536))}).Facts.RulePaths).To(Equal(patterns(rulePath, "src")))
		Expect(runOnce(doctor.Input{FS: ruleTree(wide)}).Facts.RulePaths).To(Equal(patterns(rulePath, "src")))
		Expect(findingsOf(runOnce(doctor.Input{FS: ruleTree(wider)}), unreadRulePaths)).To(HaveLen(1))
	})

	DescribeTable("gets none where it is plainly meant for every file, or says nothing of paths",
		func(content string) {
			report := runOnce(doctor.Input{FS: ruleTree(content)})

			expectNoFindings(report)
			Expect(report.Facts.RulePaths).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		},
		Entry("no frontmatter", "Use tabs.\n"),
		Entry("no paths", "---\ndescription: x\n---\n"),
		Entry("broken YAML with no paths", "---\ndescription: \"x\n---\n"),
		Entry("broken YAML that only speaks of paths", "---\ndescription: \"the paths: of x\n---\n"),
		Entry("broken YAML with the word in the middle of a line", "---\nx:\n  - \"a\" b\ny: the paths: of x\n---\n"),
		Entry("broken YAML with a key that ends in the word", "---\nx:\n  - \"a\" b\nmypaths: a\n---\n"),
		Entry("broken YAML with a key that starts with the word", "---\nx:\n  - \"a\" b\npaths of x: a\n---\n"),
		Entry("broken YAML with the word on a line of its own", "---\nx:\n  - \"a\" b\npaths\n---\n"),
		Entry("broken YAML with a complex key that starts with the word", "---\nx:\n  - \"a\" b\n? paths of x\n: a\n---\n"),
		Entry("text on top", "---\nhello\n---\n"),
		Entry("no value", "---\npaths:\n---\n"),
		Entry("null", "---\npaths: ~\n---\n"),
		Entry("empty text", "---\npaths: \"\"\n---\n"),
		Entry("an empty list", "---\npaths: []\n---\n"),
		Entry("**", "---\npaths: \"**\"\n---\n"),
		Entry("**/**", "---\npaths: [\"**\", \"**/**\"]\n---\n"),
		Entry("paths in another key's mapping", "---\nmetadata:\n  paths: 5\n---\n"),
	)

	DescribeTable("gets none for a file that is no rule Claude Code loads",
		func(tree fstest.MapFS) {
			report := runOnce(doctor.Input{FS: tree})

			Expect(findingsOf(report, unreadRulePaths)).To(BeEmpty())
			Expect(report.Facts.RulePaths).To(BeEmpty())
		},
		Entry("CLAUDE.md", fstest.MapFS{"CLAUDE.md": file("---\npaths: 5\n---\n")}),
		Entry("a file of another kind among the rules", fstest.MapFS{".claude/rules/r.txt": file("---\npaths: 5\n---\n")}),
		Entry("a file an import names", fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("---\npaths: 5\n---\n")}),
		Entry("a skill", fstest.MapFS{".claude/skills/x/SKILL.md": file("---\npaths: 5\n---\n")}),
		Entry("a rule that claudeMdExcludes names", fstest.MapFS{
			".claude/settings.json": file(`{"claudeMdExcludes": ["**/rules/**"]}`), rulePath: file("---\npaths: 5\n---\n"),
		}),
		Entry("a rule with patterns that claudeMdExcludes names", fstest.MapFS{
			".claude/settings.json": file(`{"claudeMdExcludes": ["**/rules/**"]}`), rulePath: file("---\npaths: a.js\n---\n"),
		}),
	)

	It("never takes a pattern for a reference to a file", func() {
		report := runOnce(doctor.Input{FS: ruleTree("---\npaths: docs/none.md\n---\n")})

		Expect(report.Facts.RulePaths).To(Equal(patterns(rulePath, "docs/none.md")))
		expectNoFindings(report)
	})

	It("gets one for a rule of a package and one that git ignores, each at its own path", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			".gitignore": file("mine.md\n"), ".claude/rules/mine.md": file("---\npaths: 5\n---\n"), "pkg/.claude/rules/go/r.md": file("---\npaths: 5\n---\n"),
		}})

		found := findingsOf(report, unreadRulePaths)
		Expect(found).To(HaveLen(2))
		Expect([]string{found[0].Path, found[1].Path}).To(Equal([]string{".claude/rules/mine.md", "pkg/.claude/rules/go/r.md"}))
	})

	It("gives one finding for a rule that several links lead to, at the first path, with the others beside it", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			"shared/r.md": file("---\npaths: 5\n---\n"), ".claude/rules/a.md": link("../../shared/r.md"),
			".claude/rules/b.md": link("../../shared/r.md"), "pkg/.claude/rules/c.md": link("../../../shared/r.md"),
		}, Limits: doctor.Limits{MaxRelatedLocations: 1}})

		found := findingsOf(report, unreadRulePaths)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(".claude/rules/a.md"))
		at := doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 9}
		Expect(found[0].RelatedLocations).To(Equal([]doctor.Location{{Path: ".claude/rules/b.md", Range: &at}}))
		Expect(found[0].RelatedLocationsLeftOut).To(Equal(1))
	})

	It("keeps at most max_findings_per_rule of them, and says how many it left out", func() {
		tree := fstest.MapFS{}
		for _, name := range []string{"a", "b", "c"} {
			tree[".claude/rules/"+name+".md"] = file("---\npaths: 5\n---\n")
		}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFindingsPerRule: 2}})

		found := findingsOf(report, unreadRulePaths)
		Expect(found).To(HaveLen(2))
		Expect(found[1].Path).To(Equal(".claude/rules/b.md"))
		Expect(report.Notices).To(ContainElement(notice(doctor.NoticeLimitReached, ".", true,
			doctor.NoticeDetail{Limit: "max_findings_per_rule", Value: 2, RuleID: unreadRulePaths, Count: 1})))
	})
})
