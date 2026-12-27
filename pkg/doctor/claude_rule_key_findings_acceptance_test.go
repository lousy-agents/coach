package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// lostPaths is what a finding says of a rule that says which files it is for in a way that Claude Code does not read.
type lostPaths struct {
	problem, advice, subject string
	at                       doctor.Range
	evidence                 string
}

func expectLostPaths(content string, want lostPaths) doctor.Finding {
	GinkgoHelper()
	report := runOnce(doctor.Input{FS: ruleTree(content)})
	Expect(report.Facts.RulePaths).To(BeEmpty())
	Expect(report.Findings).To(HaveLen(1))
	finding := report.Findings[0]
	Expect(finding.RuleID).To(Equal(unreadRulePaths))
	Expect(finding.Severity).To(Equal(doctor.SeverityMedium))
	Expect(finding.Blocking).To(BeFalse())
	Expect(finding.Problem).To(ContainSubstring(want.problem))
	Expect(finding.Problem).To(ContainSubstring("loads the rule for every file"))
	Expect(finding.Remediation).To(ContainSubstring(want.advice))
	Expect(finding.Subject.Text).To(Equal(want.subject))
	Expect(finding.Range).To(HaveValue(Equal(want.at)))
	Expect(finding.Evidence.Text).To(Equal(want.evidence))
	Expect(report.Notices).To(BeEmpty())
	Expect(report.Complete).To(BeTrue())
	return finding
}

const (
	cutEarly     = "ends this rule's frontmatter at the first ---"
	cutAdvice    = "Take that --- out of the lines above paths"
	neverClosed  = "No line of --- closes this rule's frontmatter"
	closeAdvice  = "Add a line of --- after the last key"
	otherName    = "Claude Code reads only the key paths"
	nameAdvice   = "Name the key paths"
	otherTool    = "the key that another tool uses"
	besideAdvice = "Claude Code reads only `paths`. Add it beside the other tool's key"
)

var _ = Describe("A rule that says which files it is for where Claude Code does not read it (consensus panel round 25, Q5)", func() {
	DescribeTable("gets a finding that is sure, where Claude Code surely reads no paths",
		func(content string, want lostPaths) {
			finding := expectLostPaths(content, want)

			Expect(finding.Confidence).To(Equal(doctor.ConfidenceHigh))
			Expect(finding.Basis).To(Equal(doctor.BasisDeterministic))
		},
		Entry("dashes in a description above it", "---\ndescription: a --- b\npaths: src/**\n---\nText.\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(3, 1, 14), "paths: src/**"}),
		Entry("dashes in quotes above it", "---\ndescription: \"a --- b\"\npaths: src/**\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(3, 1, 14), "paths: src/**"}),
		Entry("dashes in a comment above it, and a list", "---\n# --- who ---\npaths:\n  - \"src/**\"\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(3, 1, 7), "paths:"}),
		Entry("a line of four dashes above it", "---\nname: x\n----\npaths: src/**\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(4, 1, 14), "paths: src/**"}),
		Entry("dashes above it, CRLF line ends", "---\r\ndescription: a --- b\r\npaths: src/**\r\n---\r\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(3, 1, 14), "paths: src/**"}),
		Entry("dashes above it, below empty paths", "---\npaths:\nx: a --- b\npaths: src/**\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(4, 1, 14), "paths: src/**"}),
		Entry("dashes above it, and a blank line between", "---\ndescription: a --- b\n\npaths: src/**\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(4, 1, 14), "paths: src/**"}),
		Entry("indented dashes above it", "---\ndescription: |\n  one\n  ---\n  two\npaths: \"src/**\"\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(6, 1, 16), "paths: \"src/**\""}),
		Entry("dashes with a space before them above it", "---\ndescription: x\n --- \npaths: src/**\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(4, 1, 14), "paths: src/**"}),
		Entry("dashes above it, and a list below it, CRLF line ends", "---\r\ndescription: a --- b\r\npaths:\r\n  - src/**\r\n---\r\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(3, 1, 7), "paths:"}),
		Entry("dashes between another tool's key and it", "---\nglobs: src/**\ndescription: a --- b\npaths: src/**\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(4, 1, 14), "paths: src/**"}),
		Entry("an exclusion without quotes in a list", "---\npaths:\n  - \"src/**\"\n  - !**/*.test.ts\n---\n", lostPaths{"cannot parse this rule's frontmatter", "double quotes around each pattern", "paths", onLine(2, 1, 7), "paths:"}),
		Entry("dashes above it, after a BOM", "\ufeff---\ndescription: a --- b\npaths: src/**\n---\n", lostPaths{cutEarly, cutAdvice, "paths", onLine(3, 1, 14), "paths: src/**"}),
		Entry("Paths", "---\nPaths: src/**\n---\n", lostPaths{otherName, nameAdvice, "Paths", onLine(2, 1, 14), "Paths: src/**"}),
		Entry("PATHS, a list", "---\ndescription: x\nPATHS:\n  - src/**\n---\n", lostPaths{otherName, nameAdvice, "PATHS", onLine(3, 1, 7), "PATHS:"}),
		Entry("path", "---\npath: **/*.ts\n---\n", lostPaths{otherName, nameAdvice, "path", onLine(2, 1, 14), "path: **/*.ts"}),
		Entry("path in quotes, beside empty paths", "---\npaths:\n\"path\": src/**\n---\n", lostPaths{otherName, nameAdvice, "path", onLine(3, 1, 15), `"path": src/**`}),
		Entry("path beside another tool's key", "---\nglobs: src/**\npath: src/**\n---\n", lostPaths{otherName, nameAdvice, "path", onLine(3, 1, 13), "path: src/**"}),
	)

	DescribeTable("gets a finding of medium confidence, where the text may be meant for something else",
		func(content string, want lostPaths) {
			finding := expectLostPaths(content, want)

			Expect(finding.Confidence).To(Equal(doctor.ConfidenceMedium))
			Expect(finding.Basis).To(Equal(doctor.BasisHeuristic))
		},
		Entry("no closing line", "---\npaths: src/**\n# Rule\n", lostPaths{neverClosed, closeAdvice, "paths", onLine(2, 1, 14), "paths: src/**"}),
		Entry("no closing line, a list below another key", "---  \ndescription: x\npaths:\n  - \"src/**\"\n\n# Rule\n", lostPaths{neverClosed, closeAdvice, "paths", onLine(3, 1, 7), "paths:"}),
		Entry("no closing line, CRLF line ends", "---\r\npaths: src/**\r\n\r\nText.\r\n", lostPaths{neverClosed, closeAdvice, "paths", onLine(2, 1, 14), "paths: src/**"}),
		Entry("no closing line, and dashes inside", "---\ndescription: a --- b\npaths: src/**\n\nText.\n", lostPaths{neverClosed, closeAdvice, "paths", onLine(3, 1, 14), "paths: src/**"}),
		Entry("globs", "---\ndescription: x\nglobs: **/*.ts,**/*.tsx\nalwaysApply: false\n---\n", lostPaths{otherTool, besideAdvice, "globs", onLine(3, 1, 24), "globs: **/*.ts,**/*.tsx"}),
		Entry("globs, a list", "---\nglobs: [\"src/**\"]\n---\n", lostPaths{otherTool, besideAdvice, "globs", onLine(2, 1, 18), `globs: ["src/**"]`}),
		Entry("no closing line, and a table below", "---\npaths: **/*.ts\n\n# Rule\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n", lostPaths{neverClosed, closeAdvice, "paths", onLine(2, 1, 15), "paths: **/*.ts"}),
		Entry("applyTo beside alwaysApply", "---\napplyTo: src/**\nalwaysApply: true\n---\n", lostPaths{otherTool, besideAdvice, "applyTo", onLine(2, 1, 16), "applyTo: src/**"}),
		Entry("globs beside paths with no text in them", "---\npaths: \" \"\nglobs: src/**\n---\n", lostPaths{otherTool, besideAdvice, "globs", onLine(3, 1, 14), "globs: src/**"}),
		Entry("globs beside an empty list of paths", "---\npaths: []\nglobs: src/**\n---\n", lostPaths{otherTool, besideAdvice, "globs", onLine(3, 1, 14), "globs: src/**"}),
		Entry("applyTo", "---\napplyTo: \"src/**\"\n---\n", lostPaths{otherTool, besideAdvice, "applyTo", onLine(2, 1, 18), `applyTo: "src/**"`}),
	)

	DescribeTable("gets none where nothing is lost", func(content string) {
		report := runOnce(doctor.Input{FS: ruleTree(content)})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
	},
		Entry("dashes below the paths", "---\npaths: src/**\ndescription: a --- b\n---\n"),
		Entry("dashes above no paths", "---\ndescription: a --- b\n---\n"),
		Entry("an example of paths below frontmatter that was closed", "---\ndescription: x\n---\n\n```yaml\n---\npaths: src/**\n---\n```\n"),
		Entry("an example below a closing line with spaces around it", "---\ndescription: x\n --- \npaths: src/**\n"),
		Entry("paths that are read above dashes, with no closing line", "---\npaths: \"**\"\ndescription: a --- b\n"),
		Entry("empty paths below dashes", "---\ndescription: a --- b\npaths:\n---\n"),
		Entry("empty paths above another key, below dashes", "---\ndescription: a --- b\npaths:   # all\nx: y\n---\n"),
		Entry("paths for every file below dashes", "---\ndescription: a --- b\npaths: [\"**\", '**/*']\n---\n"),
		Entry("paths for every file, with no closing line", "---\npaths: **\n\nText.\n"),
		Entry("globs that name every file first", "---\nglobs: [\"**\", \"src/**\"]\n---\n"),
		Entry("globs that name every file last", "---\nglobs: [\"src/**\", \"**\"]\n---\n"),
		Entry("globs that name every file in one text", "---\nglobs: \"*.md, **/*\"\n---\n"),
		Entry("paths deeper than the margin, below dashes", "---\ndescription: a --- b\n  paths: src/**\n---\n"),
		Entry("a word that starts like it, below dashes", "---\ndescription: a --- b\npaths:are fine\nmypaths: a\n---\n"),
		Entry("a line of dashes on top, and paths after a blank line", "---\n\npaths: src/**\n"),
		Entry("a line of dashes on top, and prose", "---\nAll paths: are read.\n"),
		Entry("no frontmatter", "paths: src/**\n"),
		Entry("a first line that is more than dashes", "----\npaths: src/**\n"),
		Entry("globs beside paths", "---\nglobs: \"**/*.js\"\npaths: src/**\n---\n"),
		Entry("globs beside a list of paths", "---\nglobs: \"**/*.js\"\npaths: [src/**]\n---\n"),
		Entry("applyTo beside paths for every file", "---\napplyTo: \"src/**\"\npaths: \"**\"\n---\n"),
		Entry("empty globs", "---\ndescription: x\nglobs:\nalwaysApply: false\n---\n"),
		Entry("globs that Cursor does not use", "---\nglobs: src/**\nalwaysApply: true\n---\n"),
		Entry("applyTo for every file", "---\napplyTo: \"**\"\n---\n"),
		Entry("globs for every file", "---\nglobs: [\"**/*\", \"*\"]\n---\n"),
		Entry("globs with no text", "---\nglobs: 5\n---\n"),
		Entry("globs in another key's mapping", "---\nmetadata:\n  globs: src/**\n---\n"),
		Entry("a key that only holds the word", "---\nfilepath: src/a.ts\n---\n"),
		Entry("a description about paths and globs", "---\ndescription: \"path, globs: and applyTo\"\n---\n"),
	)

	It("gets one finding, not two, when paths is there and wrong", func() {
		found := runOnce(doctor.Input{FS: ruleTree("---\npaths: 5\nglobs: src/**\n---\n")}).Findings

		Expect(found).To(HaveLen(1))
		Expect(found[0].Problem).To(ContainSubstring("holds no text"))
	})

	It("stays complete for a key of another tool whose value doctor cannot read, since Claude Code loads the rule for every file whatever it holds", func() {
		aliases := "---\nx: &a b\ny: [" + strings.TrimSuffix(strings.Repeat("*a, ", 11), ", ") + "]\nglobs: src/**\n---\n"
		report := runOnce(doctor.Input{FS: ruleTree(aliases)})

		expectNoFindings(report)
		Expect(report.Notices).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	})

	It("gives none for a key of another tool in a file that is no rule", func() {
		for _, name := range []string{"CLAUDE.md", ".claude/skills/x/SKILL.md", ".github/copilot-instructions.md"} {
			expectNoFindings(runOnce(doctor.Input{FS: fstest.MapFS{name: file("---\nglobs: src/**\n---\nText.\n"), "CLAUDE.md": file("---\nglobs: src/**\n---\nText.\n")}}))
		}
	})

	It("finds an instruction file of Copilot that is linked as a rule, at the rule's path", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			".github/instructions/a.instructions.md": file("---\napplyTo: \"src/**\"\n---\n"), ".claude/rules/a.md": link("../../.github/instructions/a.instructions.md"),
			"CLAUDE.md": file("Text.\n"), ".github/copilot-instructions.md": file("Text.\n"),
		}})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Path).To(Equal(".claude/rules/a.md"))
		Expect(report.Facts.ApplyTo).To(Equal(patterns(".github/instructions/a.instructions.md", "src/**")))
	})
})
