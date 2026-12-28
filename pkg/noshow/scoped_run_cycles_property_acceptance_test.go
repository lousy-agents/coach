package noshow_test

import (
	"math/rand/v2"
	"slices"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A scoped run at links in many small repositories with links back up to folders they lie in (#1486, DR-21)", func() {
	It("blocks, warns or is incomplete at each path as a full run is there", func() {
		random := rand.New(rand.NewPCG(1486, 28))
		found, outside := 0, 0
		for range 2000 {
			tree := randomRoundTree(random)
			full := runOnce(noshow.Input{FS: tree.MapFS})

			for _, finding := range linkFindings(full) {
				report := scopedTo(tree.MapFS, finding.Path)

				Expect(sameLinkFinding(report, finding)).To(BeTrue(), "%s in %s", finding.Path, tree)
				Expect(report.Scope.FullScanAdvised).To(BeTrue(), "%s in %s", finding.Path, tree)
				found++
			}
			for _, notice := range full.Notices {
				if notice.Code == noshow.NoticeSymlinkOutsideRoot && notice.Incomplete {
					Expect(scopedTo(tree.MapFS, notice.Path).Complete).To(BeFalse(), "%s in %s", notice.Path, tree)
					outside++
				}
			}
			blocking := realsThatBlock(full, tree)
			for name := range tree.MapFS {
				for real := range realsThatBlock(scopedTo(tree.MapFS, name), tree) {
					Expect(blocking).To(HaveKey(real), "%s in %s", name, tree)
				}
			}
		}
		Expect(found).To(BeNumerically(">", 200))
		Expect(outside).To(BeNumerically(">", 200))
	})
})

// sameLinkFinding reports whether report finds the link of finding at the same path, with the same verdict.
func sameLinkFinding(report noshow.Report, finding noshow.Finding) bool {
	return slices.ContainsFunc(linkFindings(report), func(other noshow.Finding) bool {
		return other.ID == finding.ID && other.Blocking == finding.Blocking && other.Problem == finding.Problem
	})
}
