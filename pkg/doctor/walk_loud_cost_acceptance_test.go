package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const defaultLinkCopies = 5000

// expectFailClosedCost runs tree and checks that it fails closed in work that grows with the tree and
// max_link_copies, however many paths its links make: the run is incomplete, every notice but check-failed is a cut,
// max_depth cuts at most one per real entry, and the copies stop at one max_link_copies or max_entries cut at most.
func expectFailClosedCost(tree fstest.MapFS) {
	report, work, _ := runCost(newIndexedFS(tree))

	Expect(work).To(BeNumerically("<=", workPerEntry*(treeSize(tree)+defaultLinkCopies)), "work")
	Expect(report.Complete).To(BeFalse())
	depthCuts, otherCuts := 0, 0
	for _, n := range report.Notices {
		switch {
		case n.Code == doctor.NoticeCheckFailed || n.Code == doctor.NoticeSymlinkCycle:
		case n.Code == doctor.NoticeLimitReached && n.Detail.Limit == "max_depth":
			depthCuts++
		default:
			Expect(n.Code).To(Equal(doctor.NoticeLimitReached), n.Path)
			otherCuts++
		}
	}
	Expect(depthCuts).To(BeNumerically("<=", treeSize(tree)))
	Expect(otherCuts).To(BeNumerically("<=", 1))
	Expect(depthCuts + otherCuts).To(BeNumerically(">=", 1))
}

var _ = Describe("doctor.Run's cost on groups of folders that link to each other inside a copy (review round 6, R6-H1)", func() {
	DescribeTable("with no agent file in the group, it follows no link inside the copy and stays complete, in work that grows with the tree",
		func(tree fstest.MapFS) {
			report, _ := expectLinearCost(tree)

			Expect(report.Complete).To(BeTrue())
			Expect(report.Notices).To(BeEmpty())
		},
		Entry("a complete group of 12 folders", completeGroupTree(12, false)),
		Entry("70 sibling folders, one with a subfolder", subfolderLinkFarm(70, false)),
		Entry("a random group of 60 folders with 3 links each", randomGroupTree(60, 3, 1, false)),
	)

	DescribeTable("with an agent file in the group, it copies until max_link_copies and stops there, in work that grows with the tree and the limit",
		expectFailClosedCost,
		Entry("a complete group of 12 folders", completeGroupTree(12, true)),
		Entry("70 sibling folders, one with a subfolder", subfolderLinkFarm(70, true)),
		Entry("a random group of 60 folders with 3 links each", randomGroupTree(60, 3, 1, true)),
	)

	When("a copy below a link meets a link back to its parent, with no agent file", func() {
		It("does not follow it, so only the walk reports the cycle at its own path, and stays complete", func() {
			tree := fstest.MapFS{"docs/x": link("../lib"), "lib/sub/up": link(".."), "lib/sub/k.md": {}}

			report, _ := expectLinearCost(tree)

			Expect(report.Complete).To(BeTrue())
			expectNotices(report, notice(doctor.NoticeSymlinkCycle, "lib/sub/up", false, doctor.NoticeDetail{}))
		})
	})
})

var _ = Describe("Links a copy records as cycles count against max_link_copies (consensus panel Q18, rule 6)", func() {
	When("a copy meets more links back to its own folder than max_link_copies allows", func() {
		It("stops the copies with one limit-reached notice at the link being copied", func() {
			tree := fstest.MapFS{"a": link("lib"), "lib/AGENTS.md": {}}
			for _, name := range []string{"b1", "b2", "b3", "b4", "b5"} {
				tree["lib/"+name] = link(".")
			}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxLinkCopies: 3}})

			Expect(limitNotices(report)).To(Equal([]doctor.Notice{limitReached("a", "max_link_copies", 3)}))
		})
	})

	When("400 paths lead into a folder of 20,000 links back to itself", func() {
		It("stops at max_link_copies, in work that grows with the tree and the limit", func() {
			expectFailClosedCost(backLinkFolderTree(400, 20000))
		})
	})
})
