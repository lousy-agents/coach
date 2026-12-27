package latency_test

import (
	"io/fs"
	"runtime"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const pinnedWith = "go1.27.5"

// expectAllocations fails when a call allocates more often than its pin says. The count differs by less than one in a
// thousand from run to run, and by one in two hundred under the race detector, so the pin holds for both builds with two in
// a hundred to spare. The least room is 20 allocations: go.mod's version of Go makes up to 14 more in a small call than the
// newer one that CI uses.
func expectAllocations(c call, repository fs.FS, pin int) {
	GinkgoHelper()
	runs := 5
	if pin > 200_000 {
		runs = 1
	}
	allocated := testing.AllocsPerRun(runs, func() {
		if _, err := c(repository); err != nil {
			panic(err)
		}
	})
	AddReportEntry("allocations", int(allocated))
	Expect(int(allocated)).To(BeNumerically("<=", pin+max(pin/50, 20)),
		"the pin is %d, counted by %s; this is %s. Take the new allocations out, or set the pin to the new count in the change that needs them and say why there.", pin, pinnedWith, runtime.Version())
}

var _ = Describe("how often a call allocates", Ordered, ContinueOnFailure, func() {
	var medium *repository
	var memory *memoryRepository

	BeforeAll(func() {
		medium = madeRepository(mediumRepository)
		var err error
		memory, err = medium.inMemory()
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("stays at its pin for one edited file", func(file editedFile, pending, changed int) {
		expectAllocations(pendingEdit(file.path, file.contentIn(memory)), memory, pending)
		expectAllocations(changedFile(file.path), memory, changed)
	},
		Entry("the root CLAUDE.md", editedFiles[0], 1_311, 1_160),
		Entry("a package's CLAUDE.md", editedFiles[1], 1_339, 776),
		Entry("a package's AGENTS.md", editedFiles[2], 4_410, 568),
		Entry("a Claude rule", editedFiles[3], 3_714, 493),
		Entry("a Claude command", editedFiles[4], 4_017, 3_594),
		Entry("a linked skill", editedFiles[5], 4_404, 3_893),
		Entry("a page of documentation", editedFiles[6], 3_709, 367),
		Entry("a source file", editedFiles[7], 475, 253),
	)

	DescribeTable("stays at its pin for a full scan", func(made func() *repository, pin int) {
		repository, err := made().inMemory()
		Expect(err).NotTo(HaveOccurred())

		expectAllocations(fullScan, repository, pin)
	},
		Entry("300 entries", func() *repository { return madeRepository(smallRepository) }, 6_174),
		Entry("5,000 entries", func() *repository { return medium }, 76_750),
		Entry("5,000 entries, with 300 CLAUDE.md files", linkedRepository, 394_200),
		Entry("50,000 entries", func() *repository { return madeRepository(largeRepository) }, 647_430),
	)

	It("stays at its pin for a full scan of 5,000 entries on the disk, through osfs", func() {
		if runtime.GOOS != "linux" {
			Skip("the standard library reads folders in another way on " + runtime.GOOS + ", so the pin is Linux's")
		}
		repository, err := osfs.Open(onNewDisk(medium))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(repository.Close)

		// The count is the one of a test job. go test notes each name that is opened there, to know when its cached result
		// is stale, and with -count=1, where it does not, there are 5 in 100 fewer.
		expectAllocations(fullScan, repository, 122_250)
	})

	It("fails above a pin", func() {
		failures := InterceptGomegaFailures(func() { expectAllocations(fullScan, memory, 1_000) })

		Expect(failures).To(ConsistOf(ContainSubstring("the pin is 1000")))
	})
})
