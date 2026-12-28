package noshow_test

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const ruleReferenceFolder = "../../docs/noshow/rules"

var _ = Describe("the rule reference (AC-8.3)", func() {
	It("has a complete entry for every built-in rule, which agrees with the rule's spec data", func() {
		for _, rule := range builtinRules() {
			Expect(entryProblems(readRuleEntry(rule.ID), rule)).To(BeEmpty(), rule.ID)
		}
	})

	It("has no entry for a rule the library does not have", func() {
		files, err := filepath.Glob(filepath.Join(ruleReferenceFolder, "*.md"))
		Expect(err).NotTo(HaveOccurred())
		var ids []string
		for _, file := range files {
			ids = append(ids, "noshow/"+strings.TrimSuffix(filepath.Base(file), ".md"))
		}

		Expect(ids).To(ConsistOf(builtinRuleIDs()))
	})

	DescribeTable("gives each confidence and basis the rule's findings carry, and no other", func(name string, trees ...fstest.MapFS) {
		id := "noshow/" + name
		var want []string
		for _, tree := range trees {
			want = append(want, confidencesOf(runOnce(noshow.Input{FS: tree}), id)...)
		}
		slices.Sort(want)
		want = slices.Compact(want)

		Expect(want).NotTo(BeEmpty())
		Expect(entryConfidences(readRuleEntry(id))).To(ConsistOf(want))
		for _, tree := range trees {
			for _, finding := range findingsOf(runOnce(noshow.Input{FS: tree}), id) {
				Expect(entryRow(readRuleEntry(id), "Severity")).To(ContainSubstring("`" + string(finding.Severity) + "`"))
				Expect(entryRow(readRuleEntry(id), "Blocking")).To(MatchRegexp(map[bool]string{true: `\byes\b`, false: `\bno\b`}[finding.Blocking]))
			}
		}
	},
		Entry(nil, "malformed-claude-import", docsTree("@gone.md"), docsTree("@org/chart.js"),
			fstest.MapFS{"CLAUDE.md": file(`"@a.md"`), "a.md": file("x")}, fstest.MapFS{"CLAUDE.md": file("@a.md's"), "a.md": file("x"), "z/CLAUDE.md": {Mode: fs.ModeNamedPipe}}),
		Entry(nil, "unread-claude-import", docsTree("@./docs"), claudeTree("@logo.png", fstest.MapFS{"logo.png": file("")})),
		Entry(nil, "external-claude-import", docsTree("@~/x.md"), claudeTree("@/a/b.ts", fstest.MapFS{"src/a/b.ts": file("")})),
		Entry(nil, "too-deep-claude-import", fstest.MapFS{"CLAUDE.md": file("@1.md"), "1.md": file("@2.md"), "2.md": file("@3.md"),
			"3.md": file("@4.md"), "4.md": file("@5.md")}, fstest.MapFS{"CLAUDE.md": file("@1.md"), "1.md": file("@2.md"), "2.md": file("@3.md"),
			"3.md": file("@4.md"), "4.md": file("@5.md"), "a/CLAUDE.md": {Mode: fs.ModeNamedPipe}}),
		Entry(nil, "shadowed-claude-import", fstest.MapFS{"p/CLAUDE.md": file("x"), "p/AGENTS.md": file("@a.md"), "p/a.md": file("x"), "p/q/AGENTS.md": file("@../a.md")},
			fstest.MapFS{"p/CLAUDE.md": file("x"), "p/AGENTS.md": file("@a.md"), "p/a.md": file("x"), "p/q/AGENTS.md": file("@../a.md"), "a/CLAUDE.md": {Mode: fs.ModeNamedPipe}}),
		Entry(nil, "broken-claude-mention", fstest.MapFS{".claude/commands/x.md": file("@y.txt"), ".claude/commands/y.txt": file("")}, fstest.MapFS{".claude/commands/x.md": file("@gone.md @org/chart.js")}),
		Entry(nil, "dangling-agent-link", fstest.MapFS{"CLAUDE.md": link("gone.md")}, fstest.MapFS{".claude/rules/shared": link("gone")}),
		Entry(nil, "missing-claude-md", fstest.MapFS{".claude/settings.json": file("{}")}),
		Entry(nil, "missing-copilot-instructions", fstest.MapFS{".github/agents/a.md": file("x")}),
		Entry(nil, "missing-agents-md", fstest.MapFS{".codex/config.toml": file("")}),
		Entry(nil, "broken-reference", agentsTree("[a](gone.md)", nil)),
		Entry(nil, "unread-claude-rule-paths", ruleTree("---\npaths: 5\n---\n"), ruleTree("---\nglobs: src/**\n---\n")),
		Entry(nil, "unmatchable-claude-rule-paths", ruleTree("---\npaths: ./src/**\n---\n"), ruleTree("---\npaths: \"**/*.ts **/*.js\"\n---\n")),
		Entry(nil, "unread-copilot-apply-to", instructionTree("---\napplyTo: [a]\n---\n")),
		Entry(nil, "ambiguous-copilot-apply-to", instructionTree("---\napplyTo: 5\n---\n"), instructionTree("---\napplyTo: **\n---\n")),
	)

	It("says what the fixture repository proves about noshow/broken-reference, and that it is no measured rate (AC-10.3)", func() {
		sections := entrySections(readRuleEntry(brokenReference))

		Expect(sections).To(HaveKeyWithValue("What the fixture shows", ContainSubstring("not a measure")))
	})

	Describe("the check on one entry", func() {
		rule := builtinRules()[0]
		good := plantedEntry(rule)

		It("accepts an entry with every heading in order and the rule's own data", func() {
			Expect(entryProblems(good, rule)).To(BeEmpty())
		})

		DescribeTable("reports an entry that is missing, incomplete or out of step with the spec",
			func(old, replacement, problem string) {
				Expect(good).To(ContainSubstring(old))

				Expect(entryProblems(strings.Replace(good, old, replacement, 1), rule)).To(ConsistOf(ContainSubstring(problem)))
			},
			Entry("no entry at all", good, "", "no entry"),
			Entry("a title that names another rule", "# `"+rule.ID+"`", "# `noshow/other`", "title"),
			Entry("no word on the version", newestRulesLine, "This page.", "version"),
			Entry("a heading left out", "## Why it matters\n\nText.\n\n", "", "headings"),
			Entry("a heading given twice", "## Why it matters", "## What it checks\n\nText.\n\n## Why it matters", "headings"),
			Entry("two headings swapped", "## Why it matters\n\nText.\n\n## How to fix", "## How to fix\n\nText.\n\n## Why it matters", "headings"),
			Entry("a heading with nothing under it", "## How to fix\n\nText.", "## How to fix", "How to fix is empty"),
			Entry("another severity", "| Severity | `"+string(rule.Severity)+"` |", "| Severity | `info` |", "Severity"),
			Entry("another answer on blocking", "| Blocking | yes |", "| Blocking | no |", "Blocking"),
			Entry("another harness", "| Runs when | always |", "| Runs when | `claude` is in use |", "Runs when"),
			Entry("no source address", rule.Source.URL, "https://example.com", "source"),
			Entry("no date checked", rule.Source.Checked, "2020-01-01", "date"),
		)
	})
})

// readRuleEntry returns the reference entry of a built-in rule, or "" when there is none.
func readRuleEntry(id string) string {
	GinkgoHelper()
	body, err := os.ReadFile(filepath.Join(ruleReferenceFolder, path.Base(id)+".md"))
	if os.IsNotExist(err) {
		return ""
	}
	Expect(err).NotTo(HaveOccurred())
	return string(body)
}
