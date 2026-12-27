//go:build !race

package doctor_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// rulesOfBadPatterns returns count rules, each with one text of 100 patterns that match nothing. An escape in the text keeps
// a run from saying where in it each pattern stands, so all of them are written at one place.
func rulesOfBadPatterns(count int) fstest.MapFS {
	tree := fstest.MapFS{}
	for i := range count {
		tree[fmt.Sprintf(".claude/rules/r%04d.md", i)] = file(rulePaths(fmt.Sprintf(`"\x61%04d%s"`, i, strings.Repeat(",./a/b/c/d", 100))))
	}
	return tree
}

// The race detector changes what the heap holds, so these rows run without it, as CI's distro-git job does.
var _ = Describe("The heap a run holds for the patterns of rules that match nothing (review of coach PR 1491, M5)", Serial, func() {
	const rules = 3_000

	It("keeps the words of a text once, not once for each pattern in it, while it reads the rules", func() {
		tree := &heapMeasuringFS{MapFS: rulesOfBadPatterns(rules), at: fmt.Sprintf(".claude/rules/r%04d.md", rules-1)}
		before := heapInUse()

		runOnce(doctor.Input{FS: tree})

		Expect(tree.inUse).To(BeNumerically(">", 0))
		Expect(tree.inUse - min(tree.inUse, before)).To(BeNumerically("<", 128<<20))
	})

	It("lets go of the patterns that the report has no room for once it has counted them", func() {
		tree := rulesOfBadPatterns(rules)
		before := heapInUse()

		report, held, err := doctor.RunMeasuringHeld(context.Background(), doctor.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(report.Notices).To(ContainElement(HaveField("Detail.Limit", "max_findings_per_rule")))
		Expect(held - min(held, before)).To(BeNumerically("<", 40<<20))
	})
})
