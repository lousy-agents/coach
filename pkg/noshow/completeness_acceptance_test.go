package noshow_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("When a run is complete: no error, the walk finished, and no notice is incomplete (#1427; consensus panel rounds 14, Q29, and 25, Q7)", func() {
	DescribeTable("a repository whose only agent files are ones no check could fail to decide is complete, with no notice",
		func(tree fstest.MapFS) {
			report := runOnce(noshow.Input{FS: tree})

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
		spec, err := noshow.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
		for _, path := range filesOfEveryKind(*spec) {
			report := runOnce(noshow.Input{FS: fstest.MapFS{path: file("Text.\n")}})

			Expect(report.Facts.AgentFiles).To(Equal([]string{path}))
			Expect(report.Notices).To(BeEmpty(), path)
			Expect(report.Complete).To(BeTrue(), path)
		}
	})

	DescribeTable("a gate of an AGENTS.md that it cannot tell leaves the run incomplete through what hides the answer, and through nothing else",
		func(tree fstest.MapFS, limits noshow.Limits, want ...noshow.Notice) {
			tree["pkg/AGENTS.md"] = file("@./gone.md\n")

			report := runOnce(noshow.Input{FS: tree, Limits: limits})

			Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
			Expect(report.Notices).To(Equal(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("a CLAUDE.md that leads out of the repository", fstest.MapFS{"pkg/CLAUDE.md": link("../../x.md")}, noshow.Limits{}, outsideLoaded("pkg/CLAUDE.md", noshow.ReasonAboveRoot)),
		Entry("a .claude folder that leads out of the repository", fstest.MapFS{"pkg/.claude": link("../../x")}, noshow.Limits{}, outsideLoaded("pkg/.claude", noshow.ReasonAboveRoot)),
		Entry("a CLAUDE.md that is a named pipe", fstest.MapFS{"pkg/CLAUDE.md": {Mode: fs.ModeNamedPipe}}, noshow.Limits{}, notice(noshow.NoticeUnreadableFile, "pkg/CLAUDE.md", true, reason(noshow.ReasonNotRegular))),
		Entry("a CLAUDE.md that is too large", fstest.MapFS{"pkg/CLAUDE.md": file("More than twelve bytes.\n")}, noshow.Limits{MaxFileBytes: 12}, limitReached("pkg/CLAUDE.md", "max_file_bytes", 12)),
		Entry("a .claude folder below the depth limit", fstest.MapFS{"pkg/.claude/x.md": file("")}, noshow.Limits{MaxDepth: 1}, limitReached("pkg/.claude", "max_depth", 1)),
	)

	DescribeTable("a link in a loop with its own folder hides nothing: noshow looks at what Claude Code finds there (Claude Code 2.1.358)",
		func(tree fstest.MapFS, loads bool) {
			tree["a/b/AGENTS.md"] = file("@./gone.md\n")

			report := runOnce(noshow.Input{FS: tree})

			Expect(len(subjectsOf(report, malformedImport)) > 0).To(Equal(loads))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("a CLAUDE.md that leads to its own folder", fstest.MapFS{"a/b/CLAUDE.md": link(".")}, true),
		Entry("a .claude that leads to a folder with no CLAUDE.md", fstest.MapFS{"a/b/.claude": link(".")}, true),
		Entry("a .claude that leads to the folder above, whose CLAUDE.md Claude Code has read by then", fstest.MapFS{"a/b/.claude": link("../../a"), "a/CLAUDE.md": file("Text.\n")}, true),
		Entry("a .claude that leads to the root, which has rules alone", fstest.MapFS{"a/b/.claude": link("../.."), ".claude/rules/r.md": file("Text.\n")}, true),
	)
})

func expectNoImportFindings(report noshow.Report) {
	for _, rule := range []string{malformedImport, unreadImport, externalImport, tooDeepImport} {
		ExpectWithOffset(1, subjectsOf(report, rule)).To(BeEmpty())
	}
}
