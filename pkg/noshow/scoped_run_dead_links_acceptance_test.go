package noshow_test

import (
	"fmt"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const danglingLink = "noshow/dangling-agent-link"

var _ = Describe("A scoped run at a link that leads to nothing (#1392, DR-21)", func() {
	DescribeTable("finds what a full run does, and is complete as that is",
		func(tree fstest.MapFS, path, at string) {
			full := runOnce(noshow.Input{FS: tree})
			Expect(findingsAt(full, []string{at})).To(HaveKey(HavePrefix(danglingLink)))

			report := scopedTo(tree, path)

			Expect(findingsAt(report, []string{at})).To(Equal(findingsAt(full, []string{at})))
			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Scope.FullScanAdvised).To(BeTrue())
		},
		Entry("the CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("gone.md")}, "CLAUDE.md", "CLAUDE.md"),
		Entry("one that goes round", fstest.MapFS{"AGENTS.md": link("AGENTS.md")}, "AGENTS.md", "AGENTS.md"),
		Entry("an agents.md with no AGENTS.md", fstest.MapFS{"agents.md": link("gone.md")}, "agents.md", "agents.md"),
		Entry("an agents.md beside an AGENTS.md", fstest.MapFS{"agents.md": link("gone.md"), "AGENTS.md": file("Text.\n")}, "agents.md", "agents.md"),
		Entry("a rule", fstest.MapFS{"p/.claude/rules/a.md": link("../../../gone.md")}, "p/.claude/rules/a.md", "p/.claude/rules/a.md"),
		Entry("one that git ignores", fstest.MapFS{".gitignore": gitignore("CLAUDE.local.md\n"), "CLAUDE.local.md": link("gone.md")}, "CLAUDE.local.md", "CLAUDE.local.md"),
		Entry("one that leads to what git ignores", fstest.MapFS{".gitignore": gitignore("gone.md\n"), "CLAUDE.md": link("gone.md")}, "CLAUDE.md", "CLAUDE.md"),
		Entry("one into a submodule that is not checked out", fstest.MapFS{".gitmodules": file("[submodule \"m\"]\n\tpath = m\n\turl = u\n"), "CLAUDE.md": link("m/x.md")}, "CLAUDE.md", "CLAUDE.md"),
		Entry("a folder above the named path", fstest.MapFS{".claude/rules": link("../gone")}, ".claude/rules/a.md", ".claude/rules"),
		Entry("a skill that a link to a folder leads to", fstest.MapFS{".claude/skills": link("../.agents/skills"), ".agents/skills/x/SKILL.md": link("gone.md")}, ".claude/skills/x/SKILL.md", ".agents/skills/x/SKILL.md"),
		Entry("a file in a folder that .claude/rules links to", fstest.MapFS{".claude/rules": link("../docs/rules"), "docs/rules/a.md": link("gone.md")}, "docs/rules/a.md", ".claude/rules/a.md"),
		Entry("a rule of a package whose folder of rules is a link", fstest.MapFS{"p/.claude/rules": link("../../docs/rules"), "docs/rules/a.md": link("gone.md")}, "p/.claude/rules/a.md", "p/.claude/rules/a.md"),
		Entry("the folder of a skill", fstest.MapFS{".claude/skills/x": link("../../gone")}, ".claude/skills/x/SKILL.md", ".claude/skills/x"),
		Entry("a file that is no command, in a folder that .claude/commands links to", fstest.MapFS{".claude/commands": link("../docs"), "docs/a.txt": link("gone.md")}, "docs/a.txt", ".claude/commands/a.txt"),
		Entry("a script that a hook runs", fstest.MapFS{".claude/hooks/guard.sh": link("gone.sh"), sharedSettings: hookSettings(".claude/hooks/guard.sh")}, ".claude/hooks/guard.sh", ".claude/hooks/guard.sh"),
		Entry("a script that no hook runs", fstest.MapFS{".claude/hooks/guard.sh": link("gone.sh"), sharedSettings: file("{}")}, ".claude/hooks/guard.sh", ".claude/hooks/guard.sh"),
		Entry("a SKILL.md below another", fstest.MapFS{".github/skills/x/SKILL.md": file("Text.\n"), ".github/skills/x/a/SKILL.md": link("gone.md")}, ".github/skills/x/a/SKILL.md", ".github/skills/x/a/SKILL.md"),
		Entry("a SKILL.md behind a link back up", fstest.MapFS{".claude/skills/up": link("../.."), "SKILL.md": link("gone.md")}, ".claude/skills/up/SKILL.md", ".claude/skills/up/SKILL.md"),
		Entry("a command behind one, through a link to another folder", fstest.MapFS{"p/.claude/rules/up": link("../.."), "p/docs": link("../lib"), "lib/x.md": link("gone.md")}, "p/.claude/rules/up/docs/x.md", "p/.claude/rules/up/docs/x.md"),
		Entry("a file at the root, where .claude/commands leads back up", fstest.MapFS{".claude/commands": link(".."), "docs/x.md": link("gone.md")}, "docs/x.md", ".claude/commands/docs/x.md"),
		Entry("a skill whose folder .claude/skills links to", fstest.MapFS{".claude/skills/x": link("../../lib/x"), "lib/x/SKILL.md": link("gone.md")}, "lib/x/SKILL.md", ".claude/skills/x/SKILL.md"),
	)

	It("says nothing of one at a file that it only reads to decide about the named one, and stays complete", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("gone.md"), ".claude/rules/a.md": link("gone.md"), "p/AGENTS.md": file("@x.md\n"), "p/x.md": file("")}

		report := scopedTo(tree, "p/AGENTS.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	})

	It("finds nothing at one that claudeMdExcludes names, and says so", func() {
		tree := fstest.MapFS{".claude/settings.json": file(`{"claudeMdExcludes": ["**/CLAUDE.md"]}`), "CLAUDE.md": link("gone.md")}

		report := scopedTo(tree, "CLAUDE.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(ContainElement(And(HaveField("Code", noshow.NoticeExcludedAgentFile), HaveField("Path", "CLAUDE.md"))))
	})

	It("does not look at a place that leads to another folder", func() {
		tree := fstest.MapFS{"lib/x/SKILL.md": link("gone.md"), ".claude/skills/x/SKILL.md": link("gone.md")}

		report := scopedTo(tree, "lib/x/SKILL.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(HaveEach(HaveField("Path", "lib/x/SKILL.md")))
	})

	DescribeTable("is incomplete, as a full run is, where it leads out of the repository instead and an agent loads what is there", func(tree fstest.MapFS, path, at string) {
		Expect(runOnce(noshow.Input{FS: tree}).Notices).To(ContainElement(And(HaveField("Path", at), HaveField("Incomplete", true))))

		report := scopedTo(tree, path)

		Expect(report.Notices).To(ContainElement(And(HaveField("Path", at), HaveField("Incomplete", true))))
	},
		Entry("a SKILL.md behind a link back up", fstest.MapFS{".claude/skills/up": link("../.."), "SKILL.md": link("../SKILL.md")}, ".claude/skills/up/SKILL.md", ".claude/skills/up/SKILL.md"),
		Entry("a folder on the way behind one", fstest.MapFS{".claude/commands/up": link("../.."), "docs": link("../docs")}, ".claude/commands/up/docs/x.md", ".claude/commands/up/docs"),
		Entry("a rule behind one, through a link to another folder", fstest.MapFS{"p/.claude/rules/up": link("../.."), "p/docs": link("../lib"), "lib/x.md": link("../../x.md")}, "p/.claude/rules/up/docs/x.md", "p/.claude/rules/up/docs/x.md"),
		Entry("a file in a folder that .claude/commands links to", fstest.MapFS{".claude/commands": link("../docs"), "docs/x.md": link("../../x.md")}, "docs/x.md", ".claude/commands/x.md"),
		Entry("a file at the root, where .claude/commands leads back up", fstest.MapFS{".claude/commands": link(".."), "docs/x.md": link("../../x.md")}, "docs/x.md", ".claude/commands/docs/x.md"),
	)

	DescribeTable("says of a path behind a link back up that it is not checked, as of one that is not behind any", func(tree fstest.MapFS, path string, reason noshow.NoticeReason) {
		report := scopedTo(tree, path)

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
		Expect(report.Notices).To(ContainElement(And(HaveField("Code", noshow.NoticePathNotChecked), HaveField("Path", path), HaveField("Detail.Reason", reason))))
		Expect(report.Scope.FullScanAdvised).To(Equal(reason == noshow.ReasonNotExist))
	},
		Entry("where nothing is there", fstest.MapFS{".claude/skills/up": link("../.."), "a/x.md": file("")}, ".claude/skills/up/a/SKILL.md", noshow.ReasonNotExist),
		Entry("where its folder is not there either", fstest.MapFS{".claude/skills/up": link("../..")}, ".claude/skills/up/a/SKILL.md", noshow.ReasonNotExist),
		Entry("at a folder that is skipped by name", fstest.MapFS{".claude/skills/up": link("../.."), "dist/x.md": file("")}, ".claude/skills/up/dist", noshow.ReasonSkipped),
		Entry("in a folder that is skipped by name", fstest.MapFS{".claude/skills/up": link("../.."), "dist/SKILL.md": link("../gone.md")}, ".claude/skills/up/dist/SKILL.md", noshow.ReasonSkipped),
	)

	It("says of a file behind a link back up that git ignores it, as of one that is not behind any", func() {
		tree := fstest.MapFS{".claude/commands/up": link("../.."), ".gitignore": gitignore("ign\n"), "ign/a.md": file("Text.\n")}

		report := scopedTo(tree, ".claude/commands/up/ign/b.md")

		Expect(report.Complete).To(BeTrue())
		Expect(report.Notices).To(ContainElement(And(HaveField("Code", noshow.NoticePathNotChecked), HaveField("Detail.Reason", noshow.ReasonNotExist))))
		Expect(report.Scope.FullScanAdvised).To(BeTrue())
	})

	It("says so of a dead link there that git ignores too, where a full run may find it", func() {
		tree := fstest.MapFS{".claude/commands/x": link("../../ign"), ".gitignore": gitignore("ign\n"), "ign/up": link(".."), "p/.github/instructions/a.instructions.md": link("gone")}
		path := ".claude/commands/x/up/p/.github/instructions/a.instructions.md"
		Expect(findingsAt(runOnce(noshow.Input{FS: tree}), []string{path})).NotTo(BeEmpty())

		report := scopedTo(tree, path)

		Expect(len(report.Findings) > 0 || report.Scope.FullScanAdvised).To(BeTrue())
	})

	It("is complete where a CLAUDE.md leads out of the repository and claudeMdExcludes names it, as a full run is", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("../x.md"), sharedSettings: excludingSettings("**/CLAUDE.md")}
		Expect(runOnce(noshow.Input{FS: tree}).Complete).To(BeTrue())

		report := scopedTo(tree, "CLAUDE.md")

		Expect(report.Complete).To(BeTrue())
		Expect(report.Notices).To(ContainElement(And(HaveField("Code", noshow.NoticeSymlinkOutsideRoot), HaveField("Incomplete", false))))
	})

	It("finds one that the path leads to by another way than a full run gives", func() {
		tree := fstest.MapFS{"p/.claude/rules/up": link("../.."), "p/lk": link("docs"), "p/docs/x.md": link("gone")}

		report := scopedTo(tree, "p/.claude/rules/up/lk/x.md")

		Expect(findingsAt(report, []string{"p/.claude/rules/up/docs/x.md"})).To(Equal(findingsAt(runOnce(noshow.Input{FS: tree}), []string{"p/.claude/rules/up/docs/x.md"})))
		Expect(report.Findings).To(HaveLen(1))
	})

	It("advises a full scan for one in a folder skipped by name that a link behind a link back up leads into", func() {
		tree := fstest.MapFS{"docs/.claude/rules/x": link("../../.."), "lib/deps": link("../node_modules"), "node_modules/x.md": link("gone")}
		path := "docs/.claude/rules/x/lib/deps/x.md"
		Expect(findingsAt(runOnce(noshow.Input{FS: tree}), []string{path})).NotTo(BeEmpty())

		report := scopedTo(tree, path)

		Expect(len(report.Findings) > 0 || report.Scope.FullScanAdvised).To(BeTrue())
	})

	It("is complete at many paths through the same links, as a full run is", func() {
		tree, paths := fstest.MapFS{"p/.claude/rules/up": link("../.."), "p/a": link("b"), "p/b/c": link("../d"), "p/d/e": link("../g"), "p/g/k.txt": file("")}, []string{}
		for i := range 3000 {
			paths = append(paths, fmt.Sprintf("p/.claude/rules/up/a/c/e/q%d.md", i))
		}
		Expect(runOnce(noshow.Input{FS: tree}).Complete).To(BeTrue())

		Expect(scopedTo(tree, paths...).Complete).To(BeTrue())
	})

	It("finds the folder of skills that leads to nothing, where .claude is the root, at a path below it", func() {
		report := scopedTo(fstest.MapFS{".claude": link("."), "skills": link("gone")}, ".claude/skills/x/SKILL.md")

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Path).To(Equal(".claude/skills"))
		Expect(report.Findings[0].Blocking).To(BeTrue())
	})

	It("is incomplete at a folder behind a link back up, as at any other folder", func() {
		report := scopedTo(fstest.MapFS{".claude/skills/up": link("../.."), "docs/x.md": file("")}, ".claude/skills/up/docs")

		Expect(report.Complete).To(BeFalse())
		Expect(report.Notices).To(ContainElement(And(HaveField("Code", noshow.NoticePathNotChecked), HaveField("Detail.Reason", noshow.ReasonNotRegular))))
	})

	DescribeTable("notes a link once, however many of the paths lead to it", func(target string, paths ...string) {
		tree := fstest.MapFS{"docs/.claude": link(".."), ".claude/commands/up": link("../../p"), "p/.claude/rules/a.md": link(target)}

		report := scopedTo(tree, paths...)

		at := []string{}
		for _, notice := range report.Notices {
			if notice.Code != noshow.NoticeSymlinkCycle {
				at = append(at, notice.Path)
			}
		}
		Expect(at).To(ConsistOf(slices.Compact(slices.Sorted(slices.Values(at)))))
		Expect(at).To(ContainElement("p/.claude/rules/a.md"))
	},
		Entry("a dead one behind a link back up", "gone.md", "docs/.claude/p/.claude/rules/a.md"),
		Entry("a dead one behind a link to a folder, and at its own path", "gone.md", ".claude/commands/up/.claude/rules/a.md", "p/.claude/rules/a.md"),
		Entry("one out of the repository", "../../../../x.md", ".claude/commands/up/.claude/rules/a.md", "p/.claude/rules/a.md", "docs/.claude/p/.claude/rules/a.md"),
	)

	It("takes a link that it cannot read for no link to nothing, as a full run does", func() {
		report := scopedTo(fstest.MapFS{"CLAUDE.md": link("")}, "CLAUDE.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeFalse())
		Expect(report.Scope.FullScanAdvised).To(BeFalse())
	})

	It("advises a full scan at one that is no agent file, since other files may name it", func() {
		report := scopedTo(fstest.MapFS{"docs/x.md": link("gone.md")}, "docs/x.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Scope.FullScanAdvised).To(BeTrue())
	})
})
