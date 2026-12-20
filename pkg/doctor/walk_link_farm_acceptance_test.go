package doctor_test

import (
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// siblingLinkFarm builds n directories, each holding a.md and a link to every other directory, as a hostile or careless
// tree can, where walking every path through the links would grow without bound.
func siblingLinkFarm(n int) fstest.MapFS {
	tree := fstest.MapFS{}
	for i := range n {
		tree[fmt.Sprintf("d%d/a.md", i)] = &fstest.MapFile{}
		addLinksToOthers(tree, i, n)
	}
	return tree
}

func addLinksToOthers(tree fstest.MapFS, from, n int) {
	for to := range n {
		if to != from {
			tree[fmt.Sprintf("d%d/to%d", from, to)] = link(fmt.Sprintf("../d%d", to))
		}
	}
}

var _ = Describe("doctor.Run's walk over many links", func() {
	When("directories link to each other", func() {
		It("lists each real directory once and admits each directory's files once more per link to it, so work stays linear in the tree (DR-20)", func() {
			recorded := newHookedFS(siblingLinkFarm(6), "", "", nil)

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.FileCount).To(Equal(6 + 6*5))
			Expect(report.Facts.Files).To(ContainElements("d0/a.md", "d0/to1/a.md", "d5/to4/a.md"))
			Expect(report.Facts.Files).NotTo(ContainElement("d0/to1/to2/a.md"))
			expectNotices(report)
			for name, count := range recorded.listed {
				Expect(count).To(Equal(1), name)
			}
		})
	})

	When("a link's text pads its target with many 'dir/..' steps", func() {
		It("resolves it, looking at each path at most once across the run (DR-20, DR-23)", func() {
			padded := strings.Repeat("d/../", 800) + "target.md"
			tree := fstest.MapFS{"d/x.md": &fstest.MapFile{}, "target.md": &fstest.MapFile{}}
			for i := range 50 {
				tree[fmt.Sprintf("links/l%02d.md", i)] = link("../" + padded)
			}
			recorded := newHookedFS(tree, "", "", nil)

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.FileCount).To(Equal(52))
			Expect(report.Complete).To(BeTrue())
			for name, count := range recorded.lstated {
				Expect(count).To(BeNumerically("<=", 1), name)
			}
		})
	})

	When("one resolution would read more than 4096 bytes of link text", func() {
		It("stops and names the link in a symlink-unresolved notice with reason too_long", func() {
			tree := fstest.MapFS{"d/x.md": &fstest.MapFile{}, "target.md": &fstest.MapFile{},
				"alias": link(strings.Repeat("d/../", 820) + "target.md")}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, unresolved("alias", doctor.ReasonTooLong))
		})

		It("counts the text of every link it follows on the way", func() {
			tree := fstest.MapFS{"d/x.md": &fstest.MapFile{}, "target.md": &fstest.MapFile{},
				"hop":   link(strings.Repeat("d/../", 500) + "target.md"),
				"alias": link(strings.Repeat("d/../", 400) + "hop")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(unresolved("alias", doctor.ReasonTooLong)))
			Expect(report.Facts.Files).To(ContainElement("hop"))
		})
	})
})
