package latency_test

import (
	"io/fs"
	"runtime"

	"github.com/lousy-agents/coach/pkg/noshow"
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

// repeatedRun is a call's report as text and what the call allocated.
type repeatedRun struct {
	report string
	work   uint64
}

// runTwice makes the call two times in a row on repository. The first report is written before the second run, which could
// change memory that the report still holds. Writing stays out of the count: encoding/json keeps a pool, and filling it
// again takes up to 23 allocations, more than the room of a small call.
func runTwice(c call, repository fs.FS) (first, second repeatedRun) {
	GinkgoHelper()
	for _, run := range []*repeatedRun{&first, &second} {
		var report noshow.Report
		var err error
		run.work = allocatedBy(func() { report, err = c(repository) })
		run.report = written(report, err)
	}
	return first, second
}

func mediumInMemory() *memoryRepository {
	GinkgoHelper()
	memory, err := madeRepository(mediumRepository).inMemory()
	Expect(err).NotTo(HaveOccurred())
	return memory
}

var _ = Describe("two runs in a row on the same Input", func() {
	DescribeTable("give the same report to the byte, and the second does no more work", func(c call) {
		// The first call in a process also allocates noshow's own data, which would hide what a second run does more. It is
		// made on another repository, so that the first of the two still is the first on its Input.
		_, err := c(mediumInMemory())
		Expect(err).NotTo(HaveOccurred())

		first, second := runTwice(c, mediumInMemory())

		Expect(second.report).To(Equal(first.report))
		Expect(second.work).To(BeNumerically("<=", first.work+first.work/50))
	},
		Entry("a full scan", call(fullScan)),
		Entry("a changed file", changedFile("AGENTS.md")),
		Entry("a pending edit", pendingEdit("CLAUDE.md", "@docs/gone.md\n")),
	)

	It("are seen to differ when the second changes what the first report holds", func() {
		var held *noshow.Report
		sharing := func(repository fs.FS) (noshow.Report, error) {
			if held != nil {
				held.Notices[0].Path = "changed"
				return *held, nil
			}
			held = &noshow.Report{Notices: []noshow.Notice{{Path: "as it was"}}}
			return *held, nil
		}

		first, second := runTwice(sharing, nil)

		Expect(second.report).NotTo(Equal(first.report))
	})
})
