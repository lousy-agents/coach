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
	DescribeTable("an AGENTS.md is a root where no memory file at the root or in its folder gives Claude Code text to load, whether or not another file shows that Claude Code is in use (Claude Code 2.1.358; consensus panel round 22, Q1.3, Q1.4)",
		func(tree fstest.MapFS, found bool) {
			report := runOnce(doctor.Input{FS: tree})

			subjects := subjectsOf(report, malformedImport)
			if found {
				Expect(subjects).To(Equal([]string{"gone.md"}))
			} else {
				Expect(subjects).To(BeEmpty())
			}
		},
		Entry("root AGENTS.md alone", fstest.MapFS{"AGENTS.md": file("@gone.md\n")}, true),
		Entry("root AGENTS.md, Claude in use, no CLAUDE.md", withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n")}), true),
		Entry("root AGENTS.md beside a root CLAUDE.md", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("Text.\n")}, false),
		Entry("root AGENTS.md beside .claude/CLAUDE.md", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude/CLAUDE.md": file("Text.\n")}, false),
		Entry("root AGENTS.md beside CLAUDE.local.md", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.local.md": file("Text.\n")}, false),
		Entry("root AGENTS.md beside a rule, which does not stand in for it", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude/rules/r.md": file("Text.\n")}, true),
		Entry("root AGENTS.md beside an empty CLAUDE.md", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("")}, true),
		Entry("root AGENTS.md beside a CLAUDE.md of white space", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("\ufeff \n\t\u00a0\n")}, true),
		Entry("root AGENTS.md beside a CLAUDE.md of comments", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("<!-- a -->\n<!-- b\nc -->\n")}, true),
		Entry("root AGENTS.md beside a CLAUDE.md of frontmatter", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("---\na: b\n---\n")}, true),
		Entry("root AGENTS.md beside a CLAUDE.md with a comment that never closes", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("<!-- a\n")}, false),
		Entry("root AGENTS.md beside a CLAUDE.md with text after a comment", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("<!-- a --> b\n")}, false),
		Entry("root AGENTS.md beside a CLAUDE.md with a byte order mark between spaces", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file(" \ufeff \n")}, true),
		Entry("root AGENTS.md beside a CLAUDE.md with a next-line character, which JavaScript does not trim", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("\u0085\n")}, false),
		Entry("root AGENTS.md beside a CLAUDE.md with a comment after a tab, which Markdown reads as code", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("\t<!-- a -->\n")}, false),
		Entry("root AGENTS.md beside a CLAUDE.md out of the repository that claudeMdExcludes names",
			fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": link("../../shared.md"), ".claude/settings.json": excludingSettings("**/CLAUDE.md")}, true),
		Entry("root AGENTS.md beside a .claude that leads out of the repository, where there may be a CLAUDE.md", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude": link("../../claude")}, false),
		Entry("root AGENTS.md beside a .claude that is a named pipe", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude": {Mode: fs.ModeNamedPipe}}, true),
		Entry("root AGENTS.md beside a CLAUDE.md that is a named pipe", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": {Mode: fs.ModeNamedPipe}}, false),
		Entry("a nested AGENTS.md whose .claude is a link to the folder above, whose CLAUDE.md the session has read by then",
			fstest.MapFS{"a/b/AGENTS.md": file("@gone.md\n"), "a/b/.claude": link("../../a"), "a/CLAUDE.md": file("Text.\n")}, true),
		Entry("a nested AGENTS.md below a root CLAUDE.md", fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("Text.\n")}, false),
		Entry("a nested AGENTS.md with no CLAUDE.md at the root or in its folder", fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n")}, true),
		Entry("a nested AGENTS.md beside its folder's CLAUDE.md", fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/CLAUDE.md": file("Text.\n")}, false),
		Entry("a nested AGENTS.md beside its folder's .claude/CLAUDE.md", fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/.claude/CLAUDE.md": file("Text.\n")}, false),
		Entry("a nested AGENTS.md below a folder whose CLAUDE.md is not its own", fstest.MapFS{"pkg/sub/AGENTS.md": file("@gone.md\n"), "pkg/CLAUDE.md": file("Text.\n")}, true),
		Entry(".claude/AGENTS.md with no CLAUDE.md", fstest.MapFS{".claude/AGENTS.md": file("@gone.md\n")}, true),
		Entry(".claude/AGENTS.md beside a root CLAUDE.md", fstest.MapFS{".claude/AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("Text.\n")}, false),
		Entry("a nested .claude/AGENTS.md", fstest.MapFS{"pkg/.claude/AGENTS.md": file("@gone.md\n")}, true),
		Entry("a nested .claude/AGENTS.md beside its package's CLAUDE.md", fstest.MapFS{"pkg/.claude/AGENTS.md": file("@gone.md\n"), "pkg/CLAUDE.md": file("Text.\n")}, false),
		Entry("an AGENTS.md under .agents/, which is a folder like any other", fstest.MapFS{".agents/AGENTS.md": file("@gone.md\n")}, true),
		Entry("AGENTS.override.md, which Claude never reads", withClaude(fstest.MapFS{"AGENTS.override.md": file("@gone.md\n")}), false),
		Entry("root AGENTS.md beside a git-ignored CLAUDE.local.md (M3)",
			fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.local.md": file("Text.\n"), ".gitignore": file("CLAUDE.local.md\n")}, false),
		Entry("root AGENTS.md beside a git-ignored CLAUDE.local.md with no text",
			fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.local.md": file(""), ".gitignore": file("CLAUDE.local.md\n")}, true),
		Entry("root AGENTS.md beside a git-ignored .claude folder with a CLAUDE.md",
			fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude/CLAUDE.md": file("Text.\n"), ".gitignore": file(".claude/\n")}, false),
		Entry("root AGENTS.md beside a git-ignored .claude folder with none",
			fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude/x.txt": file(""), ".gitignore": file(".claude/\n")}, true),
		Entry("root AGENTS.md beside a CLAUDE.md that is a link to a file",
			fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": link("docs/memory.md"), "docs/memory.md": file("Text.\n")}, false),
		Entry("root AGENTS.md beside a CLAUDE.md that leads out of the repository, where there may be text",
			fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": link("../../shared.md")}, false),
		Entry("root AGENTS.md beside a dangling CLAUDE.md link", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": link("gone-memory.md")}, true),
		Entry("root AGENTS.md beside a folder named CLAUDE.md", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md/notes.txt": file("")}, true),
	)

	It("opens the file whose text decides once, though it is read again for its own imports", func() {
		fsys := newImportRecordingFS(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("@gone-too.md\n")})

		report := runOnce(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone-too.md"}))
		Expect(fsys.calls("open:CLAUDE.md")).To(Equal(1))
	})

	It("leaves an AGENTS.md undecided when the file that decides cannot be read", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": file("0123456789\n@gone.md\n")}, Limits: doctor.Limits{MaxFileBytes: 12}})

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(Equal([]doctor.Notice{limitReached("CLAUDE.md", "max_file_bytes", 12)}))
	})

	It("leaves an AGENTS.md undecided when the .claude folder that may decide cannot be listed", func() {
		tree := fstest.MapFS{"AGENTS.md": file("@gone.md\n"), ".claude/CLAUDE.md": file("Text.\n")}

		report := runOnce(doctor.Input{FS: failingPathsFS{tree, map[string]error{"readdir:.claude": fs.ErrPermission}}})

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(Equal([]doctor.Notice{notice(doctor.NoticeUnreadableDirectory, ".claude", true, reason(doctor.ReasonPermission))}))
	})

	DescribeTable("roots no AGENTS.md whose gate a walk that stopped early cannot know is open (review round 2, R2-M1)",
		func(tree fstest.MapFS, limits doctor.Limits) {
			report := runOnce(doctor.Input{FS: tree, Limits: limits})

			Expect(report.Complete).To(BeFalse())
			Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
		},
		Entry("at the root, cut by max_entries in a folder that sorts before CLAUDE.md",
			withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "Build/a.txt": file(""), "Build/b.txt": file(""), "Build/c.txt": file(""), "CLAUDE.md": file("")}),
			doctor.Limits{MaxEntries: 5}),
		Entry("one level down, cut by max_entries",
			withClaude(fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/Build/a.txt": file(""), "pkg/Build/b.txt": file(""), "pkg/Build/c.txt": file(""), "pkg/CLAUDE.md": file("")}),
			doctor.Limits{MaxEntries: 6}),
		Entry("at the root, stopped by max_ignore_bytes in a folder that sorts before CLAUDE.md",
			withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "Build/.gitignore": file("*.log\n*.tmp\n"), "CLAUDE.md": file("")}),
			doctor.Limits{MaxIgnoreBytes: 4}),
		Entry("at the root, stopped by max_ignore_steps in a folder that sorts before CLAUDE.md",
			withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "Build/.gitignore": file("*.log\n*.tmp\n"), "CLAUDE.md": file("")}),
			doctor.Limits{MaxIgnoreSteps: 1}),
		Entry("in a folder a copy through a link stopped in, by max_link_copies (review round 3, R3-M1)",
			withClaude(fstest.MapFS{"pkg": link("real"), "real/sub/AGENTS.md": file("@gone.md\n"), "real/sub/CLAUDE.md": file("")}),
			doctor.Limits{MaxLinkCopies: 2}),
		Entry("beside a .claude folder that max_depth leaves out",
			fstest.MapFS{"p/AGENTS.md": file("@gone.md\n"), "p/.claude/CLAUDE.md": file("Text.\n")},
			doctor.Limits{MaxDepth: 1}),
		Entry("one level down, stopped by max_ignore_bytes",
			withClaude(fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/Build/.gitignore": file("*.log\n*.tmp\n"), "pkg/CLAUDE.md": file("")}),
			doctor.Limits{MaxIgnoreBytes: 4}),
	)

	It("roots no AGENTS.md beside a CLAUDE.md that is a link the file system cannot read", func() {
		tree := fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.md": link("memory.md"), "memory.md": file("Text.\n")}

		report := runOnce(doctor.Input{FS: allButLinksFS{tree}})

		Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
		Expect(report.Notices).To(Equal([]doctor.Notice{unresolved("CLAUDE.md", doctor.ReasonNoLinkFacts)}))
	})

	It("roots no AGENTS.md in a folder whose listing named an entry twice, which the walk refuses (review round 3, R3-L4)", func() {
		tree := extraEntriesFS{
			MapFS: withClaude(fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "pkg/z.txt": file("")}),
			extra: []fs.DirEntry{namedEntry("z.txt")}, at: "pkg",
		}

		report := runOnce(doctor.Input{FS: tree})

		Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
		Expect(report.Notices).To(Equal([]doctor.Notice{notice(doctor.NoticeUnreadableDirectory, "pkg", true, reason(doctor.ReasonInvalid))}))
	})

	It("keeps a root AGENTS.md rooted when max_depth leaves out a folder, which is no stop of the walk (review round 3, R3-L6)", func() {
		report := runOnce(doctor.Input{FS: withClaude(fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "a/b/c/x.txt": file("")}), Limits: doctor.Limits{MaxDepth: 1}})

		Expect(report.Complete).To(BeFalse())
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
	})

	It("leaves the run complete when a git-ignored CLAUDE.local.md stands in for an AGENTS.md, as when any other file does", func() {
		report := runOnce(doctor.Input{FS: ignoring("CLAUDE.local.md\n", fstest.MapFS{"AGENTS.md": file("@gone.md\n"), "CLAUDE.local.md": file("Text.\n")})})

		expectNotices(report, readThoughIgnored("CLAUDE.local.md"))
		Expect(report.Complete).To(BeTrue())
	})

	Describe("only memory files are roots (consensus panel round 13, Q27)", func() {
		DescribeTable("a Claude file that is not a memory file gets no import finding",
			func(path string) {
				report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": file(""), path: file("@src/app.ts\n"), "src/app.ts": file("")}})

				expectNoFindings(report)
				Expect(report.Facts.Edges).To(BeEmpty())
				Expect(report.Notices).To(BeEmpty())
				Expect(report.Complete).To(BeTrue())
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

	It("takes for rules what lies behind a link called .claude among the rules that leads back up (Claude Code 2.1.358)", func() {
		tree := fstest.MapFS{".claude/rules/.claude": link("../.."), "docs/x.md": file("@lost/gone.md\n")}

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), malformedImport)).To(Equal([]string{"lost/gone.md"}))
	})

	It("takes for none what lies behind one elsewhere, such as an AGENTS.md that a CLAUDE.md stands in for (Claude Code 2.1.358)", func() {
		tree := fstest.MapFS{".claude": link("."), "CLAUDE.md": file("Text.\n"), "docs/AGENTS.md": file("@lost/gone.md\n")}

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), malformedImport)).To(BeEmpty())
	})
})
