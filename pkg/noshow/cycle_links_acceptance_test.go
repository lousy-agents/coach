package noshow_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// throughCycle returns a tree with a link at up that leads back to a folder it lies in, and a README.md.
func throughCycle(up, to string, more fstest.MapFS) fstest.MapFS {
	tree := fstest.MapFS{"README.md": file(""), up: link(to)}
	maps.Copy(tree, more)
	return tree
}

var _ = Describe("A link behind another that leads back up to a folder it lies in, which an agent follows one time round (Claude Code 2.1.358, Copilot CLI 1.0.129, Codex 0.180.0 and Pi 0.73.1; #1486)", func() {
	DescribeTable("leaves the run incomplete when it leads out of the repository and an agent loads what is there", func(at string, tree fstest.MapFS) {
		report := runOnce(noshow.Input{FS: tree})

		expectNoFindings(report)
		Expect(report.Notices).To(ContainElement(outsideLoaded(at, noshow.ReasonAboveRoot)))
		Expect(report.Complete).To(BeFalse())
	},
		Entry("the root's SKILL.md, for a repository that is one skill", ".claude/skills/up/SKILL.md",
			throughCycle(".claude/skills/up", "../..", fstest.MapFS{"SKILL.md": link("../out/SKILL.md")})),
		Entry("a package's SKILL.md", "pkg/.claude/skills/up/SKILL.md",
			throughCycle("pkg/.claude/skills/up", "../..", fstest.MapFS{"pkg/SKILL.md": link("../../out/SKILL.md")})),
		Entry("the SKILL.md in a folder, where the root is the folder of skills", ".claude/skills/pdf/SKILL.md",
			throughCycle(".claude/skills", "..", fstest.MapFS{"pdf/SKILL.md": link("../../out/SKILL.md")})),
		Entry("a folder that may be a skill, where the root is the folder of skills", ".claude/skills/pdf",
			throughCycle(".claude/skills", "..", fstest.MapFS{"pdf": link("../out/pdf")})),
		Entry("the folder of skills, where .claude is the root", ".claude/skills",
			throughCycle(".claude", ".", fstest.MapFS{"skills": link("../out/skills")})),
		Entry("a Markdown file, where the root is a folder of commands", ".claude/commands/up/docs/x.md",
			throughCycle(".claude/commands/up", "../..", fstest.MapFS{"docs/x.md": link("../../out/x.md")})),
		Entry("a folder that may hold commands", ".claude/commands/up/docs",
			throughCycle(".claude/commands/up", "../..", fstest.MapFS{"docs": link("../out")})),
		Entry("a Markdown file, where the root is a folder of subagents", ".claude/agents/up/docs/x.md",
			throughCycle(".claude/agents/up", "../..", fstest.MapFS{"docs/x.md": link("../../out/x.md")})),
		Entry("a SKILL.md at any depth, for Copilot", ".github/skills/up/docs/pdf/SKILL.md",
			throughCycle(".github/skills/up", "../..", fstest.MapFS{"docs/pdf/SKILL.md": link("../../../out/SKILL.md")})),
		Entry("a folder that may hold skills, for the agents that read .agents", ".agents/skills/up/docs",
			throughCycle(".agents/skills/up", "../..", fstest.MapFS{"docs": link("../out")})),
		Entry("the root's SKILL.md, for Pi", ".pi/skills/up/SKILL.md",
			throughCycle(".pi/skills/up", "../..", fstest.MapFS{"SKILL.md": link("../out/SKILL.md")})),
		Entry("a subagent in a folder that a link in .claude leads to, where .claude is the root", ".claude/agents/x.md",
			throughCycle(".claude", ".", fstest.MapFS{"agents": link("src/agents"), "src/agents/x.md": link("../../../out/x.md")})),
	)

	It("says that Claude Code asks for approval first when it is a rule", func() {
		report := runOnce(noshow.Input{FS: throughCycle(".claude/rules/up", "../..", fstest.MapFS{"docs/x.md": link("../../out/x.md")})})

		expectNoFindings(report)
		Expect(report.Notices).To(ContainElement(outsideRule(".claude/rules/up/docs/x.md")))
		Expect(report.Complete).To(BeFalse())
	})

	DescribeTable("leaves the run complete when it leads out of the repository and no agent loads what is there", func(tree fstest.MapFS) {
		report := runOnce(noshow.Input{FS: tree})

		Expect(report.Complete).To(BeTrue())
	},
		Entry("another file beside the SKILL.md", throughCycle(".claude/skills/up", "../..", fstest.MapFS{"SKILL.md": file("Text.\n"), "forms.md": link("../out/forms.md")})),
		Entry("another folder beside the SKILL.md", throughCycle(".claude/skills/up", "../..", fstest.MapFS{"SKILL.md": file("Text.\n"), "docs": link("../out")})),
		Entry("a file of text that is no command", throughCycle(".claude/commands/up", "../..", fstest.MapFS{"docs/x.txt": link("../../out/x.txt")})),
		Entry("a folder below a skill, where Copilot and Pi look no further", throughCycle(".github/skills/up", "../..", fstest.MapFS{"SKILL.md": file("Text.\n"), "docs": link("../out")})),
		Entry("a folder in a hidden one, where they do not look", throughCycle(".github/skills/up", "../..", fstest.MapFS{".cache/x": link("../../out")})),
		Entry("anything, when the link back up is where files are loaded by name alone", throughCycle(".claude/hooks/up", "../..", fstest.MapFS{sharedSettings: hookSettings(".claude/hooks/guard.sh"), "docs": link("../out"), "x.md": link("../out/x.md")})),
		Entry("anything, when the link back up is where no agent looks", throughCycle("docs/up", "..", fstest.MapFS{"SKILL.md": link("../out/SKILL.md")})),
	)

	DescribeTable("blocks when it leads to nothing and an agent loses a file by it", func(at, own string, tree fstest.MapFS) {
		report := runOnce(noshow.Input{FS: tree})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(at))
		Expect(verdictOf(found[0])).To(Equal(blocksLink))
		Expect(report.Notices).To(ContainElement(dangling(own, noshow.ReasonNotExist)))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("the root's SKILL.md", ".claude/skills/up/SKILL.md", "SKILL.md",
			throughCycle(".claude/skills/up", "../..", fstest.MapFS{"SKILL.md": link("gone.md")})),
		Entry("a command", ".claude/commands/up/docs/x.md", "docs/x.md",
			throughCycle(".claude/commands/up", "../..", fstest.MapFS{"docs/x.md": link("gone.md")})),
		Entry("a rule", ".claude/rules/up/docs/x.md", "docs/x.md",
			throughCycle(".claude/rules/up", "../..", fstest.MapFS{"docs/x.md": link("gone.md")})),
		Entry("the folder of skills, where .claude is the root", ".claude/skills", "skills",
			throughCycle(".claude", ".", fstest.MapFS{"skills": link("gone")})),
		Entry("a script that a hook runs, where .claude is the root", ".claude/hooks/guard.sh", "hooks/guard.sh",
			throughCycle(".claude", ".", fstest.MapFS{"hooks/guard.sh": link("gone.sh"), "settings.json": hookSettings(".claude/hooks/guard.sh")})),
		Entry("a command in a folder that a link leads to, where .claude is the root", ".claude/commands/x.md", "src/commands/x.md",
			throughCycle(".claude", ".", fstest.MapFS{"commands": link("src/commands"), "src/commands/x.md": link("gone.md")})),
		Entry("a rule there", ".claude/rules/x.md", "docs/x.md",
			throughCycle(".claude", ".", fstest.MapFS{"rules": link("docs"), "docs/x.md": link("gone.md")})),
		Entry("a rule there, one folder and one link further", ".claude/rules/team/x.md", "docs/x.md",
			throughCycle(".claude", ".", fstest.MapFS{"rules/team": link("../docs"), "docs/x.md": link("gone.md")})),
		Entry("a command there, through two links", ".claude/commands/team/x.md", "docs/x.md",
			throughCycle(".claude", ".", fstest.MapFS{"commands": link("src"), "src/team": link("../docs"), "docs/x.md": link("gone.md")})),
		Entry("a file of instructions, where .github is the root", ".github/instructions/x.instructions.md", "docs/x.instructions.md",
			throughCycle(".github", ".", fstest.MapFS{"instructions": link("docs"), "docs/x.instructions.md": link("gone.md")})),
		Entry("an agent of Copilot there", ".github/agents/x.md", "docs/x.md",
			throughCycle(".github", ".", fstest.MapFS{"agents": link("docs"), "docs/x.md": link("gone.md")})),
		Entry("a hook of Copilot there", ".github/hooks/x.json", "src/x.json",
			throughCycle(".github", ".", fstest.MapFS{"hooks": link("src"), "src/x.json": link("gone.json")})),
		Entry("a rule of a package that is a .claude folder", "pkg/.claude/rules/x.md", "pkg/docs/x.md",
			throughCycle("pkg/.claude", ".", fstest.MapFS{"pkg/rules": link("docs"), "pkg/docs/x.md": link("gone.md")})),
		Entry("a command, where a folder of commands leads to one that holds only a link to the root", ".claude/commands/team/up/docs/x.md", "docs/x.md",
			throughCycle("tools/up", "..", fstest.MapFS{".claude/commands": link("../shared"), "shared/team": link("../tools"), "docs/x.md": link("gone.md")})),
		Entry("a command, the same three links down", ".claude/commands/team/go/up/docs/x.md", "docs/x.md",
			throughCycle("tools/up", "..", fstest.MapFS{".claude/commands": link("../shared"), "shared/team": link("../more"), "more/go": link("../tools"), "docs/x.md": link("gone.md")})),
		Entry("a skill that Copilot looks for among Claude Code's", ".claude/skills/up/docs/SKILL.md", "docs/SKILL.md",
			throughCycle(".claude/skills/up", "../..", fstest.MapFS{"docs/SKILL.md": link("gone.md")})),
		Entry("a skill of Copilot", ".github/skills/up/docs/pdf/SKILL.md", "docs/pdf/SKILL.md",
			throughCycle(".github/skills/up", "../..", fstest.MapFS{"docs/pdf/SKILL.md": link("gone.md")})),
		Entry("the folder of a skill, where .claude is the root", ".claude/skills/pdf", "skills/pdf",
			throughCycle(".claude", ".", fstest.MapFS{"skills/pdf": link("gone")})),
		Entry("the folder of a skill of a package that is a .claude folder", "pkg/.claude/skills/pdf", "pkg/skills/pdf",
			throughCycle("pkg/.claude", ".", fstest.MapFS{"pkg/skills/pdf": link("gone")})),
		Entry("the folder of a skill, where .agents is the root", ".agents/skills/office/pdf", "skills/office/pdf",
			throughCycle(".agents", ".", fstest.MapFS{"skills/office/pdf": link("gone")})),
		Entry("the folder of a skill in a folder that a link among the skills leads to, where .github is the root", ".github/skills/office/pdf", "shared/pdf",
			throughCycle(".github", ".", fstest.MapFS{"skills/office": link("../shared"), "shared/pdf": link("gone")})),
	)

	DescribeTable("says nothing of one that leads to nothing where no agent loses a file by it", func(tree fstest.MapFS) {
		report := runOnce(noshow.Input{FS: tree})

		Expect(linkFindings(report)).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a file beside the SKILL.md", throughCycle(".claude/skills/up", "../..", fstest.MapFS{"SKILL.md": file("Text.\n"), "forms.md": link("gone.md")})),
		Entry("a SKILL.md where no agent looks for one", throughCycle("pkg/.claude/skills/up", "../..", fstest.MapFS{"pkg/docs/SKILL.md": link("gone.md")})),
		Entry("a folder whose name does not say that it was a skill", throughCycle(".claude/skills", "..", fstest.MapFS{"current": link("releases/1")})),
		Entry("a folder in the root, behind a link among the skills there", throughCycle(".claude", ".", fstest.MapFS{"skills/up": link(".."), "current": link("releases/1")})),
		Entry("a SKILL.md below another skill", throughCycle(".agents/skills/up", "../..", fstest.MapFS{"SKILL.md": file("Text.\n"), "docs/pdf/SKILL.md": link("gone.md")})),
	)

	It("gives one finding for a link in a folder that another link leads to, by whichever way an agent comes to it", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{".claude/rules/team": link("../../lib"), ".claude/rules/up": link("../.."), "lib/x.md": link("gone.md")}})

		Expect(linkFindings(report)).To(HaveLen(1))
	})

	It("finds one behind every path of the link back up, not only behind the first", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{
			"tools/up": link(".."), ".agents/tools": link("../tools"), ".claude/skills": link("../tools"), ".agents/skills/a/SKILL.md": file("Text.\n"),
			"SKILL.md": link("../out/SKILL.md"),
		}})

		Expect(report.Notices).To(ContainElement(outsideLoaded(".claude/skills/up/SKILL.md", noshow.ReasonAboveRoot)))
		Expect(report.Complete).To(BeFalse())
	})

	DescribeTable("tells the links back up apart by what an agent loads through each", func(first, second string, tree fstest.MapFS) {
		tree[first], tree[second] = link("../../.."), link("../..")
		tree["SKILL.md"] = link("../out/SKILL.md")

		report := runOnce(noshow.Input{FS: tree})

		Expect(report.Notices).To(ContainElement(outsideLoaded(second+"/SKILL.md", noshow.ReasonAboveRoot)))
	},
		Entry("deeper than Claude Code looks, and not", ".claude/skills/a/up", ".claude/skills/up", fstest.MapFS{}),
		Entry("in a hidden folder, and not", ".agents/skills/.a/up", ".agents/skills/up", fstest.MapFS{}),
		Entry("in a skill's own folder, and not", ".agents/skills/a/up", ".agents/skills/up", fstest.MapFS{".agents/skills/a/SKILL.md": file("Text.\n")}),
	)

	It("tells a folder among the skills apart from the same one behind another link back up, where a name says nothing", func() {
		report := runOnce(noshow.Input{FS: throughCycle(".github", ".", fstest.MapFS{
			"skills/a": link(".."), "more": link("docs"), "skills/team": link("../docs"), "docs/pdf": link("gone"),
		})})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(".github/skills/team/pdf"))
		Expect(verdictOf(found[0])).To(Equal(blocksLink))
	})

	DescribeTable("goes on through the links behind the one back up, as Claude Code does among rules and commands", func(second, to string) {
		report := runOnce(noshow.Input{FS: fstest.MapFS{
			"pkg/.claude/rules/up": link("../.."), second: link(to), "docs/dead.md": link("gone.md"), "docs/import.md": file("@lost.md\n"), "docs/out.md": link("../../out/x.md"),
		}})

		folder := "pkg/.claude/rules/up/docs"
		if second != "pkg/docs" {
			folder = "pkg/.claude/rules/up" + strings.TrimPrefix(second, "pkg") + "/docs"
		}
		Expect(linkFindings(report)).To(HaveLen(1))
		Expect(linkFindings(report)[0].Path).To(Equal(folder + "/dead.md"))
		Expect(linkFindings(report)[0].Blocking).To(BeTrue())
		Expect(subjectsOf(report, "noshow/malformed-claude-import")).To(Equal([]string{"lost.md"}))
		Expect(report.Notices).To(ContainElement(outsideRule(folder + "/out.md")))
	},
		Entry("a link to another folder", "pkg/docs", "../docs"),
		Entry("another link back up, higher", "pkg/.claude/skills/up", "../../.."),
		Entry("one that no agent looks at by itself", "pkg/tools/root", "../.."),
	)

	DescribeTable("goes on behind it as far as a system opens a file by the path", func(links, nameLength int, isFound bool) {
		folder := strings.Repeat("x", nameLength)
		tree := fstest.MapFS{
			".agents/skills/up": link("../.."), "start/" + folder + "/n": link("../../.hidden/f1"), fmt.Sprintf(".hidden/f%d/SKILL.md", links): link("gone.md"),
		}
		for i := 1; i < links; i++ {
			tree[fmt.Sprintf(".hidden/f%d/%s/n", i, folder)] = link(fmt.Sprintf("../../f%d", i+1))
		}

		report := runOnce(noshow.Input{FS: tree})

		found := linkFindings(report)
		Expect(slices.ContainsFunc(found, func(f noshow.Finding) bool { return f.Blocking })).To(Equal(isFound))
	},
		Entry("through as many links as Linux follows", 39, 10, true),
		Entry("through one more", 40, 10, false),
		Entry("by a path as long as Linux takes, almost", 20, 200, true),
		Entry("by a longer one", 20, 210, false),
	)

	It("ends where links behind the one back up lead to each other", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{
			sharedSettings: excludingSettings("**/none/**"), "pkg/.claude/rules/up": link("../.."), "pkg/a": link("../lib"), "lib/b": link("../more"), "more/c": link("../lib"), "more/dead.md": link("gone.md"),
		}})

		Expect(linkFindings(report)).To(HaveLen(1))
		Expect(linkFindings(report)[0].Path).To(Equal("pkg/.claude/rules/up/a/b/dead.md"))
	})

	DescribeTable("gives one notice where max_link_copies cuts more than one search", func(folder string) {
		tree := fstest.MapFS{folder + "/keep/SKILL.md": link("gone.md")}
		for from := range 4 {
			tree[fmt.Sprintf("%s/d%d/SKILL.md", folder, from)] = link("gone.md")
			for to := range 4 {
				if to != from {
					tree[fmt.Sprintf("%s/d%d/to%d", folder, from, to)] = link(fmt.Sprintf("../d%d", to))
				}
			}
		}

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxLinkCopies: 10}})

		Expect(limitNotices(report)).To(HaveLen(1))
		Expect(report.Complete).To(BeFalse())
	},
		Entry("among Claude Code's skills", ".claude/skills"),
		Entry("among the skills that Codex, Copilot and Pi share", ".agents/skills"),
		Entry("among the rules", ".claude/rules"),
	)

	Context("when claudeMdExcludes is set", func() {
		It("asks it about the path through each link back up", func() {
			report := runOnce(noshow.Input{FS: fstest.MapFS{
				sharedSettings: excludingSettings("**/.claude/rules/a/**"), ".claude/rules/a": link("../.."), ".claude/rules/b": link("../.."), "docs/x.md": link("gone.md"),
			}})

			found := linkFindings(report)
			Expect(found).To(HaveLen(1))
			Expect(found[0].Path).To(Equal(".claude/rules/b/docs/x.md"))
			Expect(found[0].Blocking).To(BeTrue())
		})

		It("asks it about the path through each .claude folder that leads to the same one", func() {
			report := runOnce(noshow.Input{FS: fstest.MapFS{
				sharedSettings: excludingSettings("**/a/.claude/**"), "p/a/.claude": link(".."), "p/b/.claude": link(".."), "p/rules/x.md": link("gone.md"),
			}})

			Expect(linkFindings(report)).To(HaveLen(1))
			Expect(linkFindings(report)[0].Path).To(Equal("p/b/.claude/rules/x.md"))
		})

		It("leaves the run complete when it names the only path that a rule out of the repository has", func() {
			report := runOnce(noshow.Input{FS: throughCycle(".claude/rules/up", "../..", fstest.MapFS{
				sharedSettings: excludingSettings("**/.claude/rules/**"), "docs/x.md": link("../../out/x.md"),
			})})

			Expect(report.Complete).To(BeTrue())
		})

		It("goes by the path through .claude for a CLAUDE.md that it names at the other", func() {
			report := runOnce(noshow.Input{FS: throughCycle("pkg/.claude", ".", fstest.MapFS{
				sharedSettings: excludingSettings("**/pkg/CLAUDE.md"), "pkg/CLAUDE.md": link("../../out/CLAUDE.md"),
			})})

			Expect(report.Notices).To(ContainElement(outsideLoaded("pkg/.claude/CLAUDE.md", noshow.ReasonAboveRoot)))
			Expect(report.Complete).To(BeFalse())
		})
	})
})
