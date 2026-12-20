package doctor_test

import (
	"fmt"
	"path"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// deepChainTree holds a file depth folders down a chain of folders named a, and n links whose text walks down it.
func deepChainTree(depth, n int) fstest.MapFS {
	chain := strings.Repeat("a/", depth)
	tree := fstest.MapFS{chain + "t.md": {}}
	for i := range n {
		tree[fmt.Sprintf("l%03d.md", i)] = link(chain + "t.md")
	}
	return tree
}

// paddedLinkTree holds n links whose text pads its target with "d/../" steps up to nearly 4096 bytes; with distinct,
// each link leads to a file of its own.
func paddedLinkTree(n int, distinct bool) fstest.MapFS {
	tree := fstest.MapFS{"d/x.md": {}, "target.md": {}}
	for i := range n {
		target := "target.md"
		if distinct {
			target = fmt.Sprintf("t%04d.md", i)
			tree[target] = &fstest.MapFile{}
		}
		tree[fmt.Sprintf("links/l%04d.md", i)] = link("../" + strings.Repeat("d/../", 815) + target)
	}
	return tree
}

// Cost bounds per entry of the tree. A walk whose work or FS calls grow with the square of the tree, as each of the
// bugs these specs reproduce did, passes them by orders of magnitude, so they hold on any machine, however loaded.
const (
	workPerEntry  = 20
	callsPerEntry = 4
)

// expectLinearCost runs tree through an index and checks the run's work and FS calls against its size in entries.
func expectLinearCost(tree fstest.MapFS) (doctor.Report, callCounts) {
	report, work, calls := runCost(newIndexedFS(tree))
	size := treeSize(tree)

	Expect(work).To(BeNumerically("<=", workPerEntry*size), "work")
	Expect(calls.calls).To(BeNumerically("<=", callsPerEntry*size), "FS calls")
	return report, calls
}

// treeSize counts a tree's entries: its paths and every folder they imply.
func treeSize(tree fstest.MapFS) int {
	paths := map[string]bool{}
	for name := range tree {
		for p := name; p != "."; p = path.Dir(p) {
			paths[p] = true
		}
	}
	return len(paths)
}

var _ = Describe("doctor.Run's cost on trees built to slow it (review rounds 2 to 4)", func() {
	When("links lead 200 folders down a chain (R2-H2)", func() {
		It("reads the chain once for all of them, so the work grows with the tree", func() {
			report, _ := expectLinearCost(deepChainTree(200, 100))

			Expect(report.Facts.FileCount).To(Equal(100))
		})
	})

	When("a link's text walks 1,500 folders down a chain (R3-H2, R4-M1)", func() {
		It("never asks the FS about a path more than 257 segments long, so an FS that walks every path costs no more", func() {
			_, calls := expectLinearCost(deepTargetTree(1500))

			Expect(calls.deepest).To(BeNumerically("<=", 257))
		})
	})

	When("a link inside a copy leads into a 1,500-deep chain to a skill's file (R3-H1, consensus panel Q18)", func() {
		It("reads the chain once, in work that grows with it, and the copy stops at one max_depth cut", func() {
			tree := deepSearchTree(1500)

			report, work, calls := runCost(newIndexedFS(tree))

			Expect(limitNotices(report)).To(HaveLen(1))
			Expect(limitNotices(report)[0].Detail.Limit).To(Equal("max_depth"))
			Expect(work).To(BeNumerically("<=", 3*treeSize(tree)))
			Expect(calls.readDirs).To(BeNumerically("<=", treeSize(tree)))
		})
	})

	When("links pad their text with 'd/../' steps (R2-M9, R3-M4)", func() {
		DescribeTable("reads each link's padding once per folder, so the work grows with the links, not with their text",
			func(n int, distinct bool) {
				report, _ := expectLinearCost(paddedLinkTree(n, distinct))

				Expect(report.Complete).To(BeTrue())
			},
			Entry("2,000 links to one file", 2000, false),
			Entry("2,000 links, each to a file of its own", 2000, true),
			Entry("5,000 links, each to a file of its own", 5000, true),
		)
	})

	When("a link leads into a folder of 20,000 dangling links at agent files' paths (R2-M8)", func() {
		It("reports them in work that grows with the links", func() {
			tree := fstest.MapFS{".claude/skills/l": link("../../node_modules/f")}
			for i := range 20000 {
				tree[fmt.Sprintf("node_modules/f/m%05d", i)] = link("../missing")
			}

			report, _ := expectLinearCost(tree)

			Expect(report.Notices).To(HaveLen(20000))
		})
	})

	When("70 folders each link to all the others (R2-M10)", func() {
		It("lists each folder and reads each link once", func() {
			report, calls := expectLinearCost(siblingLinkFarm(70))

			Expect(report.Complete).To(BeTrue())
			Expect(calls.readDirs).To(Equal(71))
			Expect(calls.links).To(Equal(70 * 69))
		})
	})

	When("a search meets one large folder at every depth left on a chain (R5-L1)", func() {
		It("reads the folder's entries once, whatever the depth", func() {
			tree := manyRoomsTree(6, 500)

			_, work, _ := runCost(newIndexedFS(tree))

			Expect(work).To(BeNumerically("<=", 3*treeSize(tree)))
		})
	})
})
