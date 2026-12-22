package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// claudeInUse puts Claude in use through a file that is not an import root.
var claudeInUse = fstest.MapFS{".claude/settings.json": file("{}")}

// withClaude returns tree with Claude in use beside it.
func withClaude(tree fstest.MapFS) fstest.MapFS {
	for name, f := range claudeInUse {
		if _, found := tree[name]; !found {
			tree[name] = f
		}
	}
	return tree
}

var _ = Describe("Which files are Claude @import roots", func() {
	DescribeTable("an AGENTS.md is a root only where Claude Code reads it by default (consensus panel rounds 12 and 13, Q24, Q26)",
		func(tree fstest.MapFS, found bool) {
			report := runOnce(doctor.Input{FS: tree})

			subjects := subjectsOf(report, malformedImport)
			if found {
				Expect(subjects).To(Equal([]string{"gone.md"}))
			} else {
				Expect(subjects).To(BeEmpty())
			}
		},
		Entry("root AGENTS.md, Claude in use, no CLAUDE.md", withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n")}), true),
		Entry("root AGENTS.md beside a root CLAUDE.md", withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("")}), false),
		Entry("root AGENTS.md beside .claude/CLAUDE.md", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude/CLAUDE.md": file("")}, false),
		Entry("root AGENTS.md beside CLAUDE.local.md", withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.local.md": file("")}), false),
		Entry("root AGENTS.md with Claude not in use", fstest.MapFS{"AGENTS.md": file("@gone.md\n")}, false),
		Entry("a nested AGENTS.md below a root CLAUDE.md", fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("")}, false),
		Entry("a nested AGENTS.md with no CLAUDE.md at the root or in its folder", withClaude(fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n")}), true),
		Entry("a nested AGENTS.md beside its folder's CLAUDE.md", withClaude(fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/CLAUDE.md": file("")}), false),
		Entry("a nested AGENTS.md below a folder whose CLAUDE.md is not its own", withClaude(fstest.MapFS{"pkg/sub/AGENTS.md": file("@gone.md\n"), "pkg/CLAUDE.md": file("")}), true),
		Entry(".claude/AGENTS.md with no CLAUDE.md", fstest.MapFS{".claude/AGENTS.md": file("@gone.md\n")}, true),
		Entry(".claude/AGENTS.md beside a root CLAUDE.md", fstest.MapFS{".claude/AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("")}, false),
		Entry("a nested .claude/AGENTS.md, which Claude never reads", withClaude(fstest.MapFS{"pkg/.claude/AGENTS.md": file("@gone.md\n")}), false),
		Entry("an AGENTS.md under .agents/, which Claude never reads", withClaude(fstest.MapFS{".agents/AGENTS.md": file("@gone.md\n")}), false),
		Entry("AGENTS.override.md, which Claude never reads", withClaude(fstest.MapFS{"AGENTS.override.md": file("@gone.md\n")}), false),
		Entry("root AGENTS.md beside a git-ignored CLAUDE.local.md (M3)",
			withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.local.md": file(""), ".gitignore": file("CLAUDE.local.md\n")}), false),
		Entry("root AGENTS.md beside a git-ignored .claude folder",
			fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude/CLAUDE.md": file(""), "pkg/CLAUDE.md": file(""), ".gitignore": file(".claude/\n")}, false),
		Entry("root AGENTS.md beside a CLAUDE.md that is a link to a file",
			withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": link("docs/memory.md"), "docs/memory.md": file("")}), false),
		Entry("root AGENTS.md beside a dangling CLAUDE.md link", withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": link("gone-memory.md")}), false),
		Entry("root AGENTS.md beside a folder named CLAUDE.md", withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md/notes.txt": file("")}), true),
	)

	DescribeTable("roots no AGENTS.md whose gate a walk that stopped early cannot know is open (review round 2, R2-M1)",
		func(tree fstest.MapFS, limits doctor.Limits, agents string) {
			report := runOnce(doctor.Input{FS: tree, Limits: limits})

			Expect(report.Complete).To(BeFalse())
			Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
			Expect(report.Notices).To(ContainElement(checkFailed(agents)))
		},
		Entry("at the root, cut by max_entries in a folder that sorts before CLAUDE.md",
			withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "Build/a.txt": file(""), "Build/b.txt": file(""), "Build/c.txt": file(""), "CLAUDE.md": file("")}),
			doctor.Limits{MaxEntries: 5}, "AGENTS.md"),
		Entry("one level down, cut by max_entries",
			withClaude(fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/Build/a.txt": file(""), "pkg/Build/b.txt": file(""), "pkg/Build/c.txt": file(""), "pkg/CLAUDE.md": file("")}),
			doctor.Limits{MaxEntries: 6}, "pkg/AGENTS.md"),
		Entry("at the root, stopped by max_ignore_bytes in a folder that sorts before CLAUDE.md",
			withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "Build/.gitignore": file("*.log\n*.tmp\n"), "CLAUDE.md": file("")}),
			doctor.Limits{MaxIgnoreBytes: 4}, "AGENTS.md"),
		Entry("in a folder a copy through a link stopped in, by max_link_copies (review round 3, R3-M1)",
			withClaude(fstest.MapFS{"pkg": link("real"), "real/sub/AGENTS.md": file("@gone.md\n"), "real/sub/CLAUDE.md": file("")}),
			doctor.Limits{MaxLinkCopies: 2}, "pkg/sub/AGENTS.md"),
		Entry("one level down, stopped by max_ignore_bytes",
			withClaude(fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/Build/.gitignore": file("*.log\n*.tmp\n"), "pkg/CLAUDE.md": file("")}),
			doctor.Limits{MaxIgnoreBytes: 4}, "pkg/AGENTS.md"),
	)

	It("roots no AGENTS.md in a folder whose listing named an entry twice, which the walk refuses (review round 3, R3-L4)", func() {
		tree := extraEntriesFS{
			MapFS: withClaude(fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/z.txt": file("")}),
			extra: []fs.DirEntry{namedEntry("z.txt")}, at: "pkg",
		}

		report := runOnce(doctor.Input{FS: tree})

		Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
		Expect(report.Notices).To(ContainElement(checkFailed("pkg/AGENTS.md")))
	})

	It("keeps a root AGENTS.md rooted when max_depth leaves out a folder, which is no stop of the walk (review round 3, R3-L6)", func() {
		report := runOnce(doctor.Input{FS: withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "a/b/c/x.txt": file("")}), Limits: doctor.Limits{MaxDepth: 1}})

		Expect(report.Complete).To(BeFalse())
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
	})

	It("keeps check-failed for an AGENTS.md beside a git-ignored CLAUDE.local.md, which it reports and never opens", func() {
		fsys := newImportRecordingFS(withClaude(fstest.MapFS{
			"AGENTS.md": file("@gone.md\n"), "CLAUDE.local.md": file(""), ".gitignore": file("CLAUDE.local.md\n"),
		}))

		report := runOnce(doctor.Input{FS: fsys})

		Expect(report.Notices).To(ContainElements(checkFailed("AGENTS.md"),
			notice(doctor.NoticeIgnoredAgentFile, "CLAUDE.local.md", false, doctor.NoticeDetail{})))
		Expect(fsys.touched("open:CLAUDE.local.md")).To(BeFalse())
		Expect(report.Complete).To(BeFalse())
	})

	It("drops the check-failed notice of an AGENTS.md it reads as a root, and keeps it for one it does not", func() {
		read := runOnce(doctor.Input{FS: withClaude(fstest.MapFS{"AGENTS.md": file("")})})
		unread := runOnce(doctor.Input{FS: fstest.MapFS{"AGENTS.md": file(""), "CLAUDE.md": file("")}})

		Expect(read.Notices).To(Equal([]doctor.Notice{checkFailed(".claude/settings.json")}))
		Expect(unread.Notices).To(Equal([]doctor.Notice{checkFailed("AGENTS.md")}))
	})

	Describe("only memory files are roots (consensus panel round 13, Q27)", func() {
		DescribeTable("a Claude file that is not a memory file keeps check-failed and gets no import finding",
			func(path string) {
				report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": file(""), path: file("@src/app.ts\n"), "src/app.ts": file("")}})

				expectNoFindings(report)
				Expect(report.Facts.Edges).To(BeEmpty())
				Expect(report.Notices).To(ContainElement(checkFailed(path)))
				Expect(report.Complete).To(BeFalse())
			},
			Entry("a command", ".claude/commands/review.md"),
			Entry("a subagent", ".claude/agents/reviewer.md"),
			Entry("a skill", ".claude/skills/x/SKILL.md"),
		)

		DescribeTable("a memory file is a root",
			func(path string) {
				report := runOnce(doctor.Input{FS: fstest.MapFS{path: file("@gone.md\n")}})

				Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
			},
			Entry("CLAUDE.md", "CLAUDE.md"),
			Entry(".claude/CLAUDE.md", ".claude/CLAUDE.md"),
			Entry("CLAUDE.local.md", "CLAUDE.local.md"),
			Entry("a nested CLAUDE.md", "pkg/CLAUDE.md"),
			Entry("a rule", ".claude/rules/style.md"),
			Entry("a nested rule", ".claude/rules/go/style.md"),
			Entry("a nested folder's rule", "pkg/.claude/rules/style.md"),
		)

		It("still expands a command file that a memory file imports, from the command's own folder", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{
				"CLAUDE.md": file("@.claude/commands/x.md\n"), ".claude/commands/x.md": file("@gone.md\n"),
			}})

			Expect(edgeStatuses(report)).To(Equal([][2]string{
				{".claude/commands/x.md", string(doctor.EdgeOK)}, {"gone.md", string(doctor.EdgeMissingTarget)},
			}))
			Expect(findingsOf(report, malformedImport)).To(HaveLen(1))
			Expect(findingsOf(report, malformedImport)[0].Path).To(Equal(".claude/commands/x.md"))
		})
	})
})
