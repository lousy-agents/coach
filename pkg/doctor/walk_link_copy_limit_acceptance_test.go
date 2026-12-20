package doctor_test

import (
	"fmt"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// linkedSkillTree holds one skill folder of n files in .agents/skills, which .claude/skills links to: a copy through
// the link reaches the folder and its n files, n+1 copies in all.
func linkedSkillTree(n int) fstest.MapFS {
	tree := fstest.MapFS{".claude/skills": link("../.agents/skills")}
	for i := range n {
		tree[fmt.Sprintf(".agents/skills/s/f%04d.md", i)] = &fstest.MapFile{}
	}
	return tree
}

func realSkillFiles(n int) []string {
	files := make([]string, 0, n)
	for i := range n {
		files = append(files, fmt.Sprintf(".agents/skills/s/f%04d.md", i))
	}
	return files
}

func copyLimit(path string, value int64) doctor.Notice {
	return limitReached(path, "max_link_copies", value)
}

var _ = Describe("doctor.Run's limit on copies through links, max_link_copies (consensus panel Q16)", func() {
	It("applies 5,000 by default and states it in inputs.limits", func() {
		report := runListing(doctor.Input{FS: treeOf("README.md")})

		Expect(report.Inputs.Limits.MaxLinkCopies).To(Equal(5000))
	})

	When("links copy exactly max_link_copies folders and files", func() {
		It("copies them all, with no limit notice", func() {
			report := runListing(doctor.Input{FS: linkedSkillTree(4999)})

			Expect(report.Facts.FileCount).To(Equal(2 * 4999))
			Expect(limitNotices(report)).To(BeEmpty())
		})
	})

	When("links would copy one more", func() {
		It("cuts the copy with one limit-reached at the link being copied, and still admits every real file", func() {
			report := runListing(doctor.Input{FS: linkedSkillTree(5000)})

			Expect(limitNotices(report)).To(Equal([]doctor.Notice{copyLimit(".claude/skills", 5000)}))
			for _, file := range realSkillFiles(5000) {
				_, found := slices.BinarySearch(report.Facts.AgentFiles, file)
				Expect(found).To(BeTrue(), file)
			}
			Expect(report.Complete).To(BeFalse())
		})
	})

	When("a farm of linked skill folders is cut at a low max_link_copies", func() {
		It("gives one notice, keeps every real file, and gives the same report whatever order the FS lists folders in", func() {
			limits := doctor.Limits{MaxLinkCopies: 10}

			report := runListing(doctor.Input{FS: agentLinkFarm(4), Limits: limits})
			reversed := runListing(doctor.Input{FS: reversedListingFS{agentLinkFarm(4)}, Limits: limits})

			Expect(limitNotices(report)).To(HaveLen(1))
			Expect(limitNotices(report)[0].Detail).To(Equal(doctor.NoticeDetail{Limit: "max_link_copies", Value: 10}))
			Expect(report.Facts.AgentFiles).To(ContainElements(
				".claude/skills/d0/SKILL.md", ".claude/skills/d1/SKILL.md", ".claude/skills/d2/SKILL.md", ".claude/skills/d3/SKILL.md"))
			Expect(reversed).To(Equal(report))
		})
	})

	When("an ordinary repository links 50 folders of 20 files", func() {
		It("copies them all and stays complete", func() {
			tree := fstest.MapFS{}
			for i := range 50 {
				tree[fmt.Sprintf("links/l%02d", i)] = link("../shared")
			}
			for i := range 20 {
				tree[fmt.Sprintf("shared/f%02d.go", i)] = &fstest.MapFile{}
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.FileCount).To(Equal(20 + 50*20))
			expectNotices(report)
		})
	})

	When("the panel's skill farms are scanned with default limits", func() {
		DescribeTable("stops at max_link_copies, so its work grows with the tree and the 5,000 copies",
			func(tree func() fstest.MapFS) {
				report, work, _ := runCost(newIndexedFS(tree()))

				Expect(work).To(BeNumerically("<=", workPerEntry*(5000+treeSize(tree()))))
				Expect(report.Facts.FileCount).To(BeNumerically("<=", 5000+len(tree())))
			},
			Entry("1,000 links to a folder of 1,000 links to a folder holding SKILL.md", func() fstest.MapFS { return kLinkFarm(1000, "SKILL.md") }),
			Entry("an 8-folder skill farm", func() fstest.MapFS { return agentLinkFarm(8) }),
		)
	})

	When("many paths reach one agent file through links", func() {
		It("opens the real file once for all of them", func() {
			recorded := &recordingFS{tree: kLinkFarm(30, "SKILL.md")}

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.AgentFiles).To(HaveLen(30 * 30))
			opens := recorded.opened()
			Expect(slices.Compact(slices.Sorted(slices.Values(opens)))).To(HaveLen(len(opens)))
		})
	})
})
