package noshow_test

import (
	"math/rand/v2"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Links to nothing in many small repositories whose agents share folders (recheck of PR 1492; #1392)", func() {
	It("blocks on one exactly where one of its paths is at a place that blocks and that claudeMdExcludes does not name", func() {
		random := rand.New(rand.NewPCG(1392, 27))
		blocked := 0
		for range 3000 {
			tree, isExcluded := randomSharedFolders(random)
			want := deadLinksThatBlock(tree, isExcluded)

			report := runOnce(noshow.Input{FS: tree})

			got := blockedDeadLinks(report, everyDeadPath(tree))
			Expect(got).To(Equal(want), (&roundTree{MapFS: tree}).String())
			blocked += len(got)
		}
		Expect(blocked).To(BeNumerically(">", 3000))
	})
})
