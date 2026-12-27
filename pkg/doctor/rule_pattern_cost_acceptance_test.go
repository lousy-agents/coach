package doctor_test

import (
	"math"
	"strings"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// quickestRun returns the shortest of five runs over a rule with content, which a stall of the machine does not touch.
func quickestRun(content string) time.Duration {
	tree := ruleTree(content)
	quickest := time.Duration(math.MaxInt64)
	for range 5 {
		start := time.Now()
		runOnce(doctor.Input{FS: tree})
		quickest = min(quickest, time.Since(start))
	}
	return quickest
}

var _ = Describe("The work a run does for one long pattern of a rule (review of coach PR 1491, M4)", Serial, func() {
	It("costs about the same whether a # or another sign stands after each space in it", func() {
		ofHashes := "---\npaths: |-\n  " + strings.Repeat(" #a", 21_700) + "\n---\n"
		ofDashes := strings.ReplaceAll(ofHashes, "#", "_")

		Expect(quickestRun(ofHashes)).To(BeNumerically("<", 5*quickestRun(ofDashes)), "each # is compared with all of the text before it")
	})
})
