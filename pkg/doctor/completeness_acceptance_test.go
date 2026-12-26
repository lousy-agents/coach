package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("When a run is complete: no error, the walk finished, and no notice is incomplete (#1427; consensus panel rounds 14, Q29, and 25, Q7)", func() {
	DescribeTable("a repository whose only agent files are ones no check could fail to decide is complete, with no notice",
		func(tree fstest.MapFS) {
			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Notices).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
			Expect(report.IncompleteCauses).To(BeEmpty())
			Expect(report.Facts.AgentFiles).NotTo(BeEmpty())
		},
		Entry("Claude Code's settings", fstest.MapFS{"CLAUDE.md": file("Text.\n"), ".claude/settings.json": file("{}")}),
		Entry("a hook", fstest.MapFS{".claude/hooks/check.sh": file("#!/bin/sh\n# @docs/gone.md\n")}),
		Entry("a command with no mention", fstest.MapFS{".claude/commands/review.md": file("Review the change.\n")}),
		Entry("a subagent, in which Claude Code reads no import", fstest.MapFS{".claude/agents/reviewer.md": file("See @docs/gone.md\n")}),
		Entry("an output style, in which Claude Code reads no import", fstest.MapFS{".claude/output-styles/terse.md": file("See @docs/gone.md\n")}),
		Entry("a file beside a SKILL.md, in which Claude Code reads no import", fstest.MapFS{".claude/skills/pdf/forms.md": file("See @docs/gone.md\n")}),
		Entry("a skill for other harnesses", fstest.MapFS{".agents/skills/pdf/SKILL.md": file("See @docs/gone.md\n")}),
		Entry("an AGENTS.md that a CLAUDE.md stands in for", fstest.MapFS{"CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@./gone.md\n")}),
		Entry("an AGENTS.override.md", fstest.MapFS{"AGENTS.override.md": file("Text.\n")}),
		Entry("Copilot's files alone", fstest.MapFS{".github/copilot-instructions.md": file("Text.\n"), ".github/agents/a.md": file("Text.\n")}),
		Entry("Codex's settings", fstest.MapFS{".codex/config.toml": file(""), "AGENTS.md": file("Text.\n")}),
		Entry("Gemini's instructions", fstest.MapFS{"GEMINI.md": file("Text.\n")}),
	)

	It("is complete for a file of every kind in the catalog", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
		for _, path := range filesOfEveryKind(*spec) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{path: file("Text.\n")}})

			Expect(report.Facts.AgentFiles).To(Equal([]string{path}))
			Expect(report.Notices).To(BeEmpty(), path)
			Expect(report.Complete).To(BeTrue(), path)
		}
	})

	DescribeTable("a gate of an AGENTS.md that it cannot tell leaves the run incomplete through what hides the answer, and through nothing else",
		func(tree fstest.MapFS, limits doctor.Limits, want ...doctor.Notice) {
			tree["pkg/AGENTS.md"] = file("@./gone.md\n")

			report := runOnce(doctor.Input{FS: tree, Limits: limits})

			Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
			Expect(report.Notices).To(Equal(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("a CLAUDE.md that leads out of the repository", fstest.MapFS{"pkg/CLAUDE.md": link("../../x.md")}, doctor.Limits{}, outsideLoaded("pkg/CLAUDE.md", doctor.ReasonAboveRoot)),
		Entry("a .claude folder that leads out of the repository", fstest.MapFS{"pkg/.claude": link("../../x")}, doctor.Limits{}, outsideLoaded("pkg/.claude", doctor.ReasonAboveRoot)),
		Entry("a CLAUDE.md that is a named pipe", fstest.MapFS{"pkg/CLAUDE.md": {Mode: fs.ModeNamedPipe}}, doctor.Limits{}, notice(doctor.NoticeUnreadableFile, "pkg/CLAUDE.md", true, reason(doctor.ReasonNotRegular))),
		Entry("a CLAUDE.md that is too large", fstest.MapFS{"pkg/CLAUDE.md": file("More than twelve bytes.\n")}, doctor.Limits{MaxFileBytes: 12}, limitReached("pkg/CLAUDE.md", "max_file_bytes", 12)),
		Entry("a .claude folder below the depth limit", fstest.MapFS{"pkg/.claude/x.md": file("")}, doctor.Limits{MaxDepth: 1}, limitReached("pkg/.claude", "max_depth", 1)),
	)

	DescribeTable("a link in a loop with its own folder hides nothing: doctor looks at what Claude Code finds there (Claude Code 2.1.358)",
		func(tree fstest.MapFS, loads bool) {
			tree["a/b/AGENTS.md"] = file("@./gone.md\n")

			report := runOnce(doctor.Input{FS: tree})

			Expect(len(subjectsOf(report, malformedImport)) > 0).To(Equal(loads))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("a CLAUDE.md that leads to its own folder", fstest.MapFS{"a/b/CLAUDE.md": link(".")}, true),
		Entry("a .claude that leads to a folder with no CLAUDE.md", fstest.MapFS{"a/b/.claude": link(".")}, true),
		Entry("a .claude that leads to the folder above, whose CLAUDE.md Claude Code has read by then", fstest.MapFS{"a/b/.claude": link("../../a"), "a/CLAUDE.md": file("Text.\n")}, true),
		Entry("a .claude that leads to the root, which has rules alone", fstest.MapFS{"a/b/.claude": link("../.."), ".claude/rules/r.md": file("Text.\n")}, true),
	)

	DescribeTable("a command or a skill that mentions a file is decided when the file is there from the root, and not when it is missing (Claude Code 2.1.358)",
		func(path, content string, want ...doctor.Notice) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{path: file(content), "docs/a.md": file("@gone.md\n"), "src/a.ts": file(""), "logo.png": file("")}})

			expectNoImportFindings(report)
			expectNotices(report, want...)
			Expect(report.Complete).To(Equal(len(want) == 0))
		},
		Entry("a file that is there", ".claude/commands/x.md", "Read @docs/a.md, then @src/a.ts, and @docs/.\n"),
		Entry("one that is not", ".claude/commands/x.md", "Read @docs/a.md\nand @docs/gone.md now\n", undecidedMention(".claude/commands/x.md", 2, 5)),
		Entry("in a command in a folder", ".claude/commands/git/x.md", "@docs/gone.md\n", undecidedMention(".claude/commands/git/x.md", 1, 1)),
		Entry("in a skill", ".claude/skills/pdf/SKILL.md", "---\nname: pdf\n---\n@docs/gone.md\n", undecidedMention(".claude/skills/pdf/SKILL.md", 4, 1)),
		Entry("from the folder of the command, where Claude Code does not look", ".claude/commands/docs/x.md", "@../../../docs/a.md\n", undecidedMention(".claude/commands/docs/x.md", 1, 1)),
		Entry("in a fenced block, which Claude Code reads too", ".claude/commands/x.md", "```\n@docs/gone.md\n```\n", undecidedMention(".claude/commands/x.md", 2, 1)),
		Entry("right after a backtick, which Claude Code does not read", ".claude/commands/x.md", "Run `@docs/gone.md`\n"),
		Entry("in the frontmatter, which Claude Code does not read", ".claude/commands/x.md", "---\ndescription: see @docs/gone.md\n---\nGo.\n"),
		Entry("in the home folder, where doctor does not look", ".claude/commands/x.md", "@~/notes.md\n", undecidedMention(".claude/commands/x.md", 1, 1)),
		Entry("a path written with a backslash", ".claude/commands/x.md", "Read @docs\\gone.md\n", undecidedMention(".claude/commands/x.md", 1, 6)),
		Entry("a path alias, whose file is there from the root", ".claude/commands/x.md", "Read @/docs/a.md\n"),
		Entry("an alias in prose", ".claude/commands/x.md", "Import from @/components or @/lib\n"),
		Entry("an absolute path", ".claude/commands/x.md", "Read @/etc/hosts.txt\n", undecidedMention(".claude/commands/x.md", 1, 6)),
		Entry("a name that reads as prose", ".claude/commands/x.md", "Ask @reviewer about @types/node and @media queries\n"),
		Entry("an email address", ".claude/commands/x.md", "Write to a@docs/gone.md\n"),
		Entry("a file Claude Code does not load as text, which is there", ".claude/commands/x.md", "@./logo.png\n"),
	)

	It("says so once for a command, at the first such mention", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/commands/x.md": file("@docs/gone.md\n@docs/gone-too.md\n")}})

		expectNotices(report, undecidedMention(".claude/commands/x.md", 1, 1))
		Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeCheckFailed, Count: 1}}))
	})

	It("says so at the command alone where another file is a link to it", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/agents/a.md": link("../commands/x.md"), ".claude/commands/x.md": file("@docs/gone.md\n")}})

		expectNotices(report, undecidedMention(".claude/commands/x.md", 1, 1))
	})

	It("says so where a command mentions more files than it reads", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/commands/x.md": file("@a.md @a.md @a.md\n@a.md\n"), "a.md": file("")}, Limits: doctor.Limits{MaxEdges: 2}})

		expectNotices(report, undecidedMention(".claude/commands/x.md", 2, 1))
	})

	It("says so for a command that a memory file imports too, whose own imports are read from its folder", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": file("@.claude/commands/x.md\n"), ".claude/commands/x.md": file("@docs/a.md\n"), "docs/a.md": file("Text.\n")}})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/a.md"}))
		Expect(report.Notices).To(BeEmpty())
	})
})

func expectNoImportFindings(report doctor.Report) {
	for _, rule := range []string{malformedImport, unreadImport, externalImport, tooDeepImport} {
		ExpectWithOffset(1, subjectsOf(report, rule)).To(BeEmpty())
	}
}
