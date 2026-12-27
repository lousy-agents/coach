package doctor_test

import (
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// reorderedSearchTree is the review's tree where a search below links meets, in every one of k folders, a link into a
// cycle of g folders before the folder that holds an agent file: a search that forgets what it learned about the
// cycle each time it finds an agent file searches the cycle k times (review round 2, R2-H1).
func reorderedSearchTree(k, g int) fstest.MapFS {
	tree := fstest.MapFS{".claude/skills/x": link("../../node_modules/P")}
	for n := range k {
		tree[fmt.Sprintf("node_modules/P/l%03d", n)] = link(fmt.Sprintf("../R/r%03d", n))
		tree[fmt.Sprintf("node_modules/R/r%03d/a", n)] = link("../../S")
		tree[fmt.Sprintf("node_modules/R/r%03d/b/f.md", n)] = &fstest.MapFile{}
	}
	for j := range g {
		tree[fmt.Sprintf("node_modules/S/x%03d/up", j)] = link("../../S")
	}
	return tree
}

// bigFolderTree links docs to a folder holding a link to a folder of n subfolders, none holding an agent file.
func bigFolderTree(n int) fstest.MapFS {
	tree := fstest.MapFS{"docs": link("node_modules/a"), "node_modules/a/dep": link("../big")}
	for i := range n {
		tree[fmt.Sprintf("node_modules/big/f%04d/x.txt", i)] = &fstest.MapFile{}
	}
	return tree
}

func cycle(path string) doctor.Notice {
	return notice(doctor.NoticeSymlinkCycle, path, false, doctor.NoticeDetail{})
}

var _ = Describe("doctor.Run's search below a link it meets inside a copy (review round 2)", func() {
	When("the search below many links reaches a cycle of folders before an agent file (R2-H1)", func() {
		It("works out each folder once, so its work grows with the tree", func() {
			report, _ := expectLinearCost(reorderedSearchTree(300, 300))

			Expect(report.Facts.FileCount).To(Equal(300))
		})
	})

	When("the search below a link would examine more entries than max_entries allows (R2-M1)", func() {
		It("counts them, and stops with one limit-reached at the link being copied instead of reading complete", func() {
			recorded := newHookedFS(bigFolderTree(5000), "", "", nil)

			report := runListing(doctor.Input{FS: recorded, Limits: doctor.Limits{MaxEntries: 10, MaxDepth: 2}})

			Expect(limitNotices(report)).To(Equal([]doctor.Notice{limitReached("docs", "max_entries", 10)}))
			Expect(report.Complete).To(BeFalse())
			Expect(len(recorded.listed)).To(BeNumerically("<=", 12))
		})
	})

	When("a nested link's target holds no agent file but leaves a check undecided where the link puts it (R2-H3)", func() {
		It("follows it to a dangling link beside a skill, and gives that its finding at the link's path", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{".claude/skills": link("../kit"), "kit/b": link("../other"), "other/forms.md": link("missing.md")}})

			Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{".claude/skills/b/forms.md"}))
		})

		DescribeTable("follows it and reports what is undecided at the link's path, as a link the walk met itself would, so the run is incomplete",
			func(tree fs.FS, want []doctor.Notice) {
				report := runListing(doctor.Input{FS: tree})

				expectNotices(report, want...)
				Expect(report.Complete).To(BeFalse())
			},
			Entry("a named pipe at an agent file's path",
				fstest.MapFS{".claude/skills": link("../kit"), "kit/b": link("../other"), "other/SKILL.md": {Mode: fs.ModeNamedPipe}},
				[]doctor.Notice{
					notice(doctor.NoticeSpecialFile, "other/SKILL.md", false, reason(doctor.ReasonNamedPipe)),
					notice(doctor.NoticeUnreadableFile, ".claude/skills/b/SKILL.md", true, reason(doctor.ReasonNotRegular)),
				}),
			Entry("a folder that cannot be listed",
				failingPathsFS{
					tree:    fstest.MapFS{".claude": link("node_modules/c"), "node_modules/c/rules": link("../r"), "node_modules/r/x.md": {}},
					failing: map[string]error{"readdir:node_modules/r": fs.ErrPermission},
				},
				[]doctor.Notice{notice(doctor.NoticeUnreadableDirectory, ".claude/rules", true, reason(doctor.ReasonPermission))}),
		)
	})

	When("an agent file lies behind a chain of nested links (R2-M11)", func() {
		It("follows every link in the chain and admits it at the path a harness loads it from", func() {
			tree := fstest.MapFS{".claude/skills": link("../a"), "a/x": link("../b"), "b/y": link("../c"), "c/SKILL.md": {}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.AgentFiles).To(Equal([]string{".claude/skills/x/y/SKILL.md"}))
		})
	})

	When("nested links form a cycle that the search meets before it finds an agent file (R2-M11)", func() {
		It("still follows a later link into that cycle, because every folder on it reaches the agent file", func() {
			tree := fstest.MapFS{
				".claude/skills/s1": link("../../node_modules/R"),
				"node_modules/R/n":  link("../X"), "node_modules/R/o": link("../P"),
				"node_modules/X/a": link("../P"), "node_modules/X/b": link("../Q"),
				"node_modules/P/up":       link("../X"),
				"node_modules/Q/SKILL.md": {},
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.AgentFiles).To(Equal([]string{".claude/skills/s1/n/b/SKILL.md", ".claude/skills/s1/o/up/b/SKILL.md"}))
			Expect(report.Notices).To(ContainElements(cycle(".claude/skills/s1/n/a/up"), cycle(".claude/skills/s1/o/up/a")))
		})
	})

	When("one folder is copied where a harness loads agent files and where it does not (R2-M11)", func() {
		It("decides its nested links separately at each, so only the agent location gets the skill", func() {
			tree := fstest.MapFS{
				".claude/skills/k": link("../../node_modules/K"), "docs/k": link("../node_modules/K"),
				"node_modules/K/n": link("../S"), "node_modules/S/SKILL.md": {},
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{".claude/skills/k/n/SKILL.md"}))
		})
	})

	When("a skip pair would empty the copy of a nested link's target (R2-L1)", func() {
		It("does not count the target as holding an agent file, so it is not followed", func() {
			tree := fstest.MapFS{
				"docs/v": link("../node_modules/v"), "node_modules/v/tests": link("../t"),
				"node_modules/t/fixtures/AGENTS.md": {},
			}

			recorded := newHookedFS(tree, "", "", nil)

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.Files).To(BeEmpty())
			expectNotices(report)
			Expect(recorded.listed).NotTo(HaveKey("node_modules/t/fixtures"))
		})
	})
})
