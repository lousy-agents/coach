package doctor_test

import (
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A scoped run in a repository with something unusual (Story 11)", func() {
	const (
		malformed = "doctor/malformed-claude-import"
		mention   = "doctor/broken-claude-mention"
	)
	broken := file("@gone.md\n")

	DescribeTable("decides an import as a full run does where a file that a session loads leads to it", func(tree fstest.MapFS) {
		tree["docs/a.md"] = broken

		Expect(foundIn(scopedTo(tree, "docs/a.md"))).To(Equal([]foundAt{{malformed, "docs/a.md", "gone.md"}}))
		expectScopedAsFull(tree, runOnce(doctor.Input{FS: tree}), []string{"docs/a.md"})
	},
		Entry("a rule in a folder of rules", fstest.MapFS{".claude/rules/deep/r.md": file("@../../../docs/a.md\n")}),
		Entry("a rule in a folder that is named like one", fstest.MapFS{".claude/rules/x.md/r.md": file("@../../../docs/a.md\n")}),
		Entry("an AGENTS.md in a .claude folder", fstest.MapFS{"docs/.claude/AGENTS.md": file("@../a.md\n")}),
		Entry("a CLAUDE.md in the .claude folder of a folder above", fstest.MapFS{"docs/.claude/CLAUDE.md": file("@../a.md\n")}),
	)

	DescribeTable("agrees with a full run at each file", func(tree fstest.MapFS) {
		full := runOnce(doctor.Input{FS: tree})
		for _, path := range filesOf(tree) {
			expectScopedAsFull(tree, full, []string{path})
		}
	},
		Entry("where an import and a mention may be a path alias, or cannot for want of a folder", fstest.MapFS{
			"CLAUDE.md": file("@/b @/b/c\n"), ".claude/commands/c.md": file("see @/b and @/b/c\n"),
		}),
		Entry("where git ignores the SKILL.md in a folder of commands", fstest.MapFS{
			".gitignore": gitignore("SKILL.md\n"), ".claude/commands/SKILL.md": file("x"), ".claude/commands/c.md": file("see @gone.md\n"),
		}),
		Entry("where a mention names a file beside it, which is a command, one of a skill or one that git ignores", fstest.MapFS{
			".gitignore": gitignore("ignored.md\n"), ".claude/commands/c.md": file("see @d.md, @x/a.md, @x/SKILL.md and @ignored.md\n"), ".claude/commands/d.md": file("x"),
			".claude/commands/x/a.md": file("x"), ".claude/commands/x/SKILL.md": file("x"), ".claude/commands/ignored.md": file("x"),
		}),
		Entry("where git ignores the file that a named link leads to", fstest.MapFS{
			".gitignore": gitignore("/.github/copilot-instructions.md\n"), "AGENTS.md": link(".github/copilot-instructions.md"), ".github/copilot-instructions.md": file("[a](gone.md)\n"),
		}),
		Entry("where the two CLAUDE.md of one folder lead to one file, one of them too late", fstest.MapFS{
			"p/.claude/CLAUDE.md": file("@../x.md\n"), "p/CLAUDE.md": file("@1.md\n"), "p/1.md": file("@2.md\n"), "p/2.md": file("@3.md\n"), "p/3.md": file("@x.md\n"), "p/x.md": broken,
		}),
		Entry("where a CLAUDE.local.md leads to a file that was met too late", fstest.MapFS{
			"CLAUDE.md": file("@1.md\n"), "1.md": file("@2.md\n"), "2.md": file("@3.md\n"), "3.md": file("@d.md\n"), "d.md": file("@e.md\n"), "e.md": file("x"), "CLAUDE.local.md": file("@d.md\n"),
		}),
		Entry("where git ignores a folder with a link to one above it", fstest.MapFS{
			".gitignore": gitignore("/p/\n"), "p/.claude/rules/up": link("../../q"), "p/q/.claude/rules/a.md": broken, "p/q/r": link(".."), "p/.claude/rules/b.md": broken,
		}),
	)

	DescribeTable("finds the same agent files through links to folders in folders that links lead to", func(tree fstest.MapFS, paths ...string) {
		full := runOnce(doctor.Input{FS: tree}).Facts.AgentFiles
		for _, path := range paths {
			Expect(slices.Contains(scopedTo(tree, path).Facts.AgentFiles, path)).To(Equal(slices.Contains(full, path)), path)
		}
	},
		Entry("where one leads back to the first", fstest.MapFS{
			"a": link("b"), "b/c": link("../d"), "d/CLAUDE.md": broken, "d/e": link("../b"), "b/CLAUDE.md": file("x"),
		}, "a/CLAUDE.md", "a/c/CLAUDE.md", "a/c/e/CLAUDE.md", "a/c/e/c/CLAUDE.md", "b/c/e/CLAUDE.md", "d/e/c/CLAUDE.md", "d/CLAUDE.md"),
		Entry("where one leads to the folder that the first lies in", fstest.MapFS{
			"p/a": link("../q"), "q/r/up": link("../../p"), "p/CLAUDE.md": broken, "q/r/CLAUDE.md": file("x"),
		}, "p/a/r/CLAUDE.md", "p/a/r/up/CLAUDE.md", "q/r/up/CLAUDE.md", "q/r/up/a/CLAUDE.md", "q/r/up/a/r/CLAUDE.md"),
		Entry("where one leads to a folder below a copied one", fstest.MapFS{
			"a": link("b"), "b/k/m/CLAUDE.md": broken, "b/k/m/back": link(".."), "b/k/m/root": link("../../.."), "b/k/CLAUDE.md": file("x"),
		}, "a/k/m/CLAUDE.md", "a/k/m/back/CLAUDE.md", "a/k/m/root/b/k/CLAUDE.md", "b/k/m/back/CLAUDE.md", "b/k/m/back/m/CLAUDE.md"),
		Entry("where git ignores the folders", fstest.MapFS{
			".gitignore": gitignore("/p/\n/q/\n"), "p/.claude/rules/r": link("../../../q"), "q/a.md": broken, "q/up": link("../p/.claude/rules"), "q/s/b.md": file("x"), "q/s/back": link(".."), "p/.claude/rules/c.md": file("x"),
		}, "p/.claude/rules/r/a.md", "p/.claude/rules/r/up/c.md", "p/.claude/rules/r/s/b.md", "p/.claude/rules/r/s/back/a.md", "p/.claude/rules/c.md", "p/.claude/rules/r/up/r/a.md"),
	)

	It("does not take a folder named SKILL.md for the command of its folder", func() {
		tree := fstest.MapFS{".claude/commands/SKILL.md/x.md": file("x"), ".claude/commands/c.md": file("see @gone.md\n")}

		Expect(foundIn(scopedTo(tree, ".claude/commands/c.md"))).To(Equal([]foundAt{{mention, ".claude/commands/c.md", "gone.md"}}))
	})

	It("leaves nothing open for an @/ path of one name, which is no path alias", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("@/b\n"), ".claude/commands/c.md": file("see @/b\n")}

		report := scopedTo(tree, "CLAUDE.md", ".claude/commands/c.md")

		expectNotices(report)
		Expect(report.Scope.FullScanAdvised).To(BeFalse())
	})

	It("gives what it leaves open in path order", func() {
		tree, paths, want := fstest.MapFS{}, []string{}, []doctor.Notice{}
		for _, name := range strings.Split("abcdefgh", "") {
			tree[name+".md"] = broken
			paths = append(paths, name+".md")
			want = append(want, undecided(name+".md", "load_status", malformed, "doctor/too-deep-claude-import"))
		}

		expectNotices(scopedTo(tree, paths...), want...)
	})

	It("is incomplete where a rule that may lead to the file has a name that it cannot give", func() {
		report := scopedTo(fstest.MapFS{".claude/rules/a\xff.md": file("x"), "docs/a.md": broken}, "docs/a.md")

		Expect(report.Notices).To(ContainElement(notice(doctor.NoticeUnreadableDirectory, ".claude/rules", true, reason(doctor.ReasonNonUTF8Name))))
		Expect(report.Complete).To(BeFalse())
	})

	It("takes a file for a file although doctor skips folders of its name", func() {
		expectNotices(scopedTo(fstest.MapFS{"node_modules": file("x")}, "node_modules"))
	})

	It("says only that nothing is there, also deeper than max_depth", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"a/b/x.md": file("")}, Paths: []string{"a/b/c/d/CLAUDE.md"}, Limits: doctor.Limits{MaxDepth: 2}})

		expectNotices(report, notChecked("a/b/c/d/CLAUDE.md", false, "not_exist"))
	})

	It("says nothing of what is wrong with a file that it reads only to decide", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("\xff\xfe"), "CLAUDE.local.md": broken}

		expectNotices(scopedTo(tree, "CLAUDE.local.md"))
	})
})
