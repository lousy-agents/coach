package latency_test

import (
	"encoding/json"
	"path"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func written(report noshow.Report, err error) string {
	GinkgoHelper()
	Expect(err).NotTo(HaveOccurred())
	text, err := json.Marshal(report)
	Expect(err).NotTo(HaveOccurred())
	return string(text)
}

// A run that stops early is fast, so each repository that a budget is measured on is held to be one that noshow checks
// in full.
var _ = Describe("the repositories that the budgets are measured on", func() {
	DescribeTable("have as many entries as the budget names, and a full scan checks all of them", func(made func() *repository, entries int) {
		r := made()
		memory, err := r.inMemory()
		Expect(err).NotTo(HaveOccurred())

		report, err := fullScan(memory)

		Expect(err).NotTo(HaveOccurred())
		Expect(r.size()).To(Equal(entries))
		Expect(report.Complete).To(BeTrue(), "%+v", report.Notices)
		Expect(report.Facts.FileCount).To(BeNumerically(">", entries*2/3))
	},
		Entry("300", func() *repository { return madeRepository(smallRepository) }, smallRepository),
		Entry("5,000", func() *repository { return madeRepository(mediumRepository) }, mediumRepository),
		Entry("5,000, with 300 CLAUDE.md files", linkedRepository, mediumRepository),
		Entry("50,000", func() *repository { return madeRepository(largeRepository) }, largeRepository),
		Entry("50,000, "+largeShapes[0].name, largeShapes[0].made, largeRepository),
		Entry("50,000, "+largeShapes[1].name, largeShapes[1].made, largeRepository),
		Entry("50,000, "+largeShapes[2].name, largeShapes[2].made, largeRepository),
	)

	It("are deep, since os.Root looks at every folder on the way to a path", func() {
		deepest := 0
		for name := range madeRepository(mediumRepository).files {
			deepest = max(deepest, strings.Count(path.Dir(name), "/")+1)
		}

		Expect(deepest).To(Equal(9))
	})

	It("read the same from the disk and from memory", func() {
		r := madeRepository(smallRepository)
		memory, err := r.inMemory()
		Expect(err).NotTo(HaveOccurred())
		dir := onNewDisk(r)

		calls := []call{fullScan}
		for _, file := range editedFiles {
			calls = append(calls, changedFile(file.path), pendingEdit(file.path, file.contentIn(memory)))
		}
		for _, c := range calls {
			Expect(written(c.onDisk(dir))).To(Equal(written(c(memory))))
		}
	})
})
