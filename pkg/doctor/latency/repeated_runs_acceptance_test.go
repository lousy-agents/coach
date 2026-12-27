package latency_test

import (
	"runtime"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func allocatedBy(work func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	work()
	runtime.ReadMemStats(&after)
	return after.Mallocs - before.Mallocs
}

var _ = Describe("two runs in a row on the same Input", func() {
	DescribeTable("give the same report to the byte, and the second does no more work", func(c call) {
		memory, err := madeRepository(mediumRepository).inMemory()
		Expect(err).NotTo(HaveOccurred())
		var first, second string

		firstWork := allocatedBy(func() { first = written(c(memory)) })
		secondWork := allocatedBy(func() { second = written(c(memory)) })

		Expect(second).To(Equal(first))
		Expect(secondWork).To(BeNumerically("<=", firstWork+firstWork/50))
	},
		Entry("a full scan", call(fullScan)),
		Entry("a changed file", changedFile("AGENTS.md")),
		Entry("a pending edit", pendingEdit("CLAUDE.md", "@docs/gone.md\n")),
	)
})
