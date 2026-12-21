package doctor_test

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Random hostile .gitignore lines (review rounds 3 and 4)", func() {
	It("cost the work of reading and compiling them, and beyond that work bounded by the path for each entry, on 40 random lines", func() {
		base := deepWork("zzz")
		entries := strings.Count(deepIgnorePath, "/") + 1
		worst := 0
		for seed := range uint64(40) {
			By(fmt.Sprintf("seed %d", seed))
			line := chainedHostileLine(seed, 16<<10)

			work := deepWork(line) - base

			extra := work - 3*(len(line)+1)/16
			worst = max(worst, extra)
			Expect(work).To(BeNumerically(">=", readWork(line)-2), "reading and compiling the line count as work")
			Expect(extra).To(BeNumerically("<=", hostileMatchBudget*entries*(len(deepIgnorePath)+1)), "%.40q", line)
		}
		GinkgoWriter.Printf("most work beyond reading: %d\n", worst)
	})

	It("ends at the run's deadline, with its error and an incomplete report, or before it, on 20 random 1 MiB lines over 1,000 entries", func() {
		for seed := range uint64(20) {
			By(fmt.Sprintf("seed %d", seed))
			expectEndsAtDeadline(flatIgnoreTree(hostileLine(seed, 1<<20), 1_000))
		}
	})
})

// hostileMatchBudget is how many steps one match may take for each byte of the path. The memo bounds a match by the
// tokens a path can reach times the path, which a chain of at most 16 links over a 40-folder path keeps to a few
// dozen; without it the same chains cost millions of steps.
const hostileMatchBudget = 16
