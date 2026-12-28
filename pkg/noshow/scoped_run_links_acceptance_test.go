package noshow_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A scoped run at a path that a link leads to (Story 11)", func() {
	const (
		malformed = "noshow/malformed-claude-import"
		mention   = "noshow/broken-claude-mention"
		tooDeep   = "noshow/too-deep-claude-import"
	)
	broken := file("@gone.md\n")

	DescribeTable("goes by the files in the folders of the named path, and not only of the file that it leads to",
		func(tree fstest.MapFS, path string) {
			Expect(foundIn(runOnce(noshow.Input{FS: tree}))).To(BeEmpty())

			report := scopedTo(tree, path)

			Expect(report.Findings).To(BeEmpty())
			expectNotices(report, undecided(path, "load_status", malformed, tooDeep))
		},
		Entry("a folder", fstest.MapFS{"libs/x/AGENTS.md": broken, "libs/x/CLAUDE.md": file("x"), "packages/x": link("../libs/x")}, "packages/x/AGENTS.md"),
		Entry("a file", fstest.MapFS{"a/AGENTS.md": broken, "a/CLAUDE.md": file("x"), "b/CLAUDE.md": file("x"), "b/AGENTS.md": link("../a/AGENTS.md")}, "b/AGENTS.md"),
	)

	It("gives the notice at each named path of one file", func() {
		tree := fstest.MapFS{"a": link("docs"), "docs/x.md": broken, "z/CLAUDE.md": file("@../docs/x.md\n")}

		expectNotices(scopedTo(tree, "a/x.md", "docs/x.md"),
			undecided("a/x.md", "load_status", malformed, tooDeep), undecided("docs/x.md", "load_status", malformed, tooDeep))
	})

	It("gives it at the path of a skill that was named, not at the file behind it", func() {
		tree := fstest.MapFS{".claude/skills": link("../.agents/skills"), ".agents/skills/x/SKILL.md": file("see @docs/none.md\n")}

		expectNotices(scopedTo(tree, ".claude/skills/x/SKILL.md"), undecidedCommand(".claude/skills/x/SKILL.md", malformed, tooDeep))
	})

	DescribeTable("gives exactly what a full run does for a file that a link leads to from where agents look (consensus round 33, Q1)",
		func(tree fstest.MapFS, path, rule, at string) {
			full := runOnce(noshow.Input{FS: tree})
			Expect(findingsAt(full, []string{at})).To(HaveKey(HavePrefix(rule)))

			report := scopedTo(tree, path)

			Expect(findingsAt(report, []string{at})).To(Equal(findingsAt(full, []string{at})))
			Expect(report.Findings).To(HaveLen(1))
		},
		Entry("the folder of one skill", fstest.MapFS{".claude/skills/x": link("../../.agents/skills/x"), ".agents/skills/x/SKILL.md": file("Read @ref.md\n"), ".agents/skills/x/ref.md": file("")},
			".agents/skills/x/SKILL.md", mention, ".claude/skills/x/SKILL.md"),
		Entry("the folder of all skills", fstest.MapFS{".claude/skills": link("../.agents/skills"), ".agents/skills/x/SKILL.md": file("Read @docs\\a.md\n"), "docs/a.md": file("")},
			".agents/skills/x/SKILL.md", mention, ".claude/skills/x/SKILL.md"),
		Entry("the folder of everything for Claude Code", fstest.MapFS{".claude": link("ai"), "ai/skills/x/SKILL.md": file("Read @docs\\a.md\n"), "docs/a.md": file("")},
			"ai/skills/x/SKILL.md", mention, ".claude/skills/x/SKILL.md"),
		Entry("the folder of commands", fstest.MapFS{".claude/commands": link("../prompts"), "prompts/a/c.md": file("Read @docs\\a.md\n"), "docs/a.md": file("")},
			"prompts/a/c.md", mention, ".claude/commands/a/c.md"),
		Entry("the folder of rules", fstest.MapFS{".claude/rules": link("../docs/rules"), "docs/rules/a.md": file("---\npaths: 3\n---\nhi\n")},
			"docs/rules/a.md", "noshow/unread-claude-rule-paths", ".claude/rules/a.md"),
		Entry("the CLAUDE.md of the root, with an import", fstest.MapFS{"CLAUDE.md": link("docs/x.md"), "docs/x.md": broken}, "docs/x.md", malformed, "CLAUDE.md"),
		Entry("the CLAUDE.md of the root, with a link", fstest.MapFS{"CLAUDE.md": link("docs/x.md"), "docs/x.md": file("[a](gone.md)\n")}, "docs/x.md", "noshow/broken-reference", "CLAUDE.md"),
		Entry("a link that git ignores, at the file it leads to", fstest.MapFS{
			".gitignore": gitignore("/.github/copilot-instructions.md\n"), ".github/copilot-instructions.md": link("../AGENTS.md"), "AGENTS.md": file("[a](gone.md)\n"),
		}, ".github/copilot-instructions.md", "noshow/broken-reference", "AGENTS.md"),
		Entry("the instructions of Copilot", fstest.MapFS{".github/copilot-instructions.md": link("../docs/x.md"), "docs/x.md": file("[a](gone.md)\n")},
			"docs/x.md", "noshow/broken-reference", ".github/copilot-instructions.md"),
	)

	It("does not name such a place when it leads to another file", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("docs/y.md"), "docs/y.md": broken, "docs/x.md": file("x"), ".claude/skills/x/SKILL.md": broken, "s/x/SKILL.md": file("x")}

		Expect(scopedTo(tree, "docs/x.md", "s/x/SKILL.md").Findings).To(BeEmpty())
	})

	DescribeTable("names the rule on mentions for a file that only a link elsewhere makes a command or skill", func(tree fstest.MapFS, path string) {
		Expect(runOnce(noshow.Input{FS: tree}).Findings).To(ContainElement(And(HaveField("RuleID", mention), HaveField("Blocking", true))))

		report := scopedTo(tree, path)

		Expect(report.Notices).To(ContainElement(And(HaveField("Path", path), HaveField("Detail.RuleIDs", ContainElement(mention)))))
	},
		Entry("a skill by another name", fstest.MapFS{".claude/skills/y": link("../../lib/x"), "lib/x/SKILL.md": file("Read @ref.md\n"), "lib/x/ref.md": file("")}, "lib/x/SKILL.md"),
		Entry("a skill of a package", fstest.MapFS{"p/.claude/skills/x": link("../../../lib/x"), "lib/x/SKILL.md": file("Read @docs\\a.md\n"), "docs/a.md": file("")}, "lib/x/SKILL.md"),
		Entry("a command", fstest.MapFS{".claude/commands/team": link("../../lib/commands"), "lib/commands/c.md": file("Read @docs\\a.md\n"), "docs/a.md": file("")}, "lib/commands/c.md"),
	)

	DescribeTable("says nothing of such a file where that rule would find nothing", func(tree fstest.MapFS, path string) {
		Expect(openAt(scopedTo(tree, path))[path]).NotTo(ContainElement(brokenMention))
	},
		Entry("a skill whose mention works", fstest.MapFS{"lib/x/SKILL.md": file("Read @docs/a.md\n"), "docs/a.md": file("")}, "lib/x/SKILL.md"),
		Entry("a file in a folder of commands that is no command", fstest.MapFS{"lib/commands/c.txt": file("Read @docs\\a.md\n"), "docs/a.md": file("")}, "lib/commands/c.txt"),
	)

	It("finds what is wrong with the rule that a path which git ignores leads to", func() {
		tree := fstest.MapFS{
			".gitignore": gitignore(".cursor/\n"), ".cursor/rules/r.md": link("../../.claude/rules/r.md"), ".claude/rules/r.md": file("---\npaths: 3\n---\n[a](gone.md)\n"),
		}

		Expect(foundIn(scopedTo(tree, ".cursor/rules/r.md"))).To(ConsistOf(
			foundAt{"noshow/unread-claude-rule-paths", ".claude/rules/r.md", "paths"}, foundAt{"noshow/broken-reference", ".claude/rules/r.md", "gone.md"},
		))
	})

	It("leaves the imports open of a linked CLAUDE.md that the settings exclude, since a memory file may import the file itself", func() {
		tree := fstest.MapFS{
			"p/CLAUDE.md": link("../docs/x.md"), "docs/x.md": file("@gone.md\n"), "q/CLAUDE.md": file("@../docs/x.md\n"),
			".claude/settings.json": file(`{"claudeMdExcludes": ["**/p/CLAUDE.md"]}`),
		}

		report := scopedTo(tree, "p/CLAUDE.md")

		Expect(openAt(report)["p/CLAUDE.md"]).To(ContainElement(malformed))
	})

	DescribeTable("looks for the link to a skill whose own folder no walk enters", func(tree fstest.MapFS, path string) {
		Expect(foundIn(scopedTo(tree, path))).To(Equal(foundIn(scopedTo(tree, ".claude/skills/x/SKILL.md"))))
		Expect(findingsOf(scopedTo(tree, path), brokenMention)).To(HaveLen(1))
	},
		Entry("a folder skipped by name", fstest.MapFS{
			".claude/skills/x": link("../../node_modules/x"), "node_modules/x/SKILL.md": file("Read @docs\\a.md\n"), "docs/a.md": file(""),
		}, "node_modules/x/SKILL.md"),
		Entry("one that git ignores", fstest.MapFS{
			".gitignore": gitignore("lib/\n"), ".claude/skills/x": link("../../lib/x"), "lib/x/SKILL.md": file("Read @docs\\a.md\n"), "docs/a.md": file(""),
		}, "lib/x/SKILL.md"),
	)

	It("finds a file by a folder of rules that is a link to a folder above", func() {
		tree := fstest.MapFS{".claude/rules": link(".."), "docs/a.md": broken}

		Expect(foundIn(scopedTo(tree, "docs/a.md"))).To(Equal([]foundAt{{malformed, foundIn(scopedTo(tree, ".claude/rules/docs/a.md"))[0].path, "gone.md"}}))
	})

	It("also looks for a link to a file in a folder that noshow skips by name", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("node_modules/p/x.md"), "node_modules/p/x.md": broken}

		Expect(foundIn(scopedTo(tree, "node_modules/p/x.md"))).To(Equal([]foundAt{{malformed, "CLAUDE.md", "gone.md"}}))
	})

	DescribeTable("finds what a full run does below a link to a folder that it lies in", func(tree fstest.MapFS, path, rule string) {
		full := findingsAt(runOnce(noshow.Input{FS: tree}), []string{path})
		Expect(full).To(HaveKey(HavePrefix(rule)))

		Expect(findingsAt(scopedTo(tree, path), []string{path})).To(Equal(full))
	},
		Entry("a repository that is a skill itself", fstest.MapFS{"SKILL.md": file("Read @docs/gone.md and @docs\\a.md\n"), "docs/a.md": file(""), ".claude/skills/x": link("../..")},
			".claude/skills/x/SKILL.md", mention),
		Entry("a page below a folder of commands", fstest.MapFS{"docs/a.md": file("see @docs\\b.md\n"), "docs/b.md": file(""), ".claude/commands/up": link("../..")},
			".claude/commands/up/docs/a.md", mention),
		Entry("a page below a folder of rules", fstest.MapFS{"docs/a.md": broken, ".claude/rules/self": link("../..")}, ".claude/rules/self/docs/a.md", malformed),
	)

	It("gives nothing for a file below such a link that was not named", func() {
		tree := fstest.MapFS{"docs/a.md": file("see @docs\\b.md\n"), "docs/b.md": file(""), "CLAUDE.md": file("@docs\\b.md\n"), ".claude/commands/up": link("../..")}

		for path := range findingsAt(scopedTo(tree, ".claude/commands/up/docs/a.md"), filesOf(tree)) {
			Fail(path)
		}
	})

	It("does not follow links round in a folder that git ignores", func() {
		tree := fstest.MapFS{
			".gitignore": gitignore("/p/.claude\n"), "p/.claude/a.md": broken, "p/.claude/rules/n/m/l": link("../../../../../q"), "q/l": link("../p/.claude"),
		}

		report := scopedTo(tree, "p/.claude/a.md")

		Expect(report.Findings).To(BeEmpty())
		expectNotices(report, undecided("p/.claude/a.md", "load_status", malformed, tooDeep))
	})
})
