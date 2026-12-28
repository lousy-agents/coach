package latency_test

import (
	"io/fs"
	"runtime"
	"testing"

	"github.com/lousy-agents/coach/pkg/noshow/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const pinnedWith = "go1.27.5"

// expectAllocations fails when a call allocates more often than its pin says, with two in a hundred to spare. The count of a
// call without ParallelReads differs by about one in a thousand from run to run, and the race detector adds up to one in a
// hundred. With the field it differs by up to two in a hundred. The least room is 20 allocations: go.mod's version of Go
// makes up to 14 more in a small call than the newer one that CI uses.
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
		Entry("the root CLAUDE.md", editedFiles[0], 1_182, 1_034),
		Entry("a package's CLAUDE.md", editedFiles[1], 1_271, 739),
		Entry("a package's AGENTS.md", editedFiles[2], 3_878, 549),
		Entry("a Claude rule", editedFiles[3], 3_233, 483),
		Entry("a Claude command", editedFiles[4], 3_493, 3_082),
		Entry("a linked skill", editedFiles[5], 3_879, 3_382),
		Entry("a page of documentation", editedFiles[6], 3_207, 345),
		Entry("a source file", editedFiles[7], 462, 241),
	)

	DescribeTable("stays at its pin for a full scan", func(made func() *repository, pin int) {
		repository, err := made().inMemory()
		Expect(err).NotTo(HaveOccurred())

		expectAllocations(fullScan, repository, pin)
	},
		Entry("300 entries", func() *repository { return madeRepository(smallRepository) }, 3_309),
		Entry("5,000 entries", func() *repository { return medium }, 27_770),
		Entry("5,000 entries, with 300 CLAUDE.md files", linkedRepository, 370_370),
		Entry("50,000 entries", func() *repository { return madeRepository(largeRepository) }, 155_590),
	)

	// The race detector's build counted these, since it makes 3 to 13 in 100 more allocations here.
	DescribeTable("stays at its pin for a full scan of 50,000 entries with ParallelReads", func(made func() *repository, pin int) {
		repository, err := made().inMemory()
		Expect(err).NotTo(HaveOccurred())

		expectAllocations(parallelScan, repository, pin)
	},
		Entry("in packages", func() *repository { return madeRepository(largeRepository) }, 198_610),
		Entry(largeShapes[0].name, largeShapes[0].made, 133_390),
		Entry(largeShapes[1].name, largeShapes[1].made, 233_100),
		Entry(largeShapes[2].name, largeShapes[2].made, 240_200),
	)

	It("stays at its pin for a full scan of 5,000 entries on the disk, through osfs", func() {
		if runtime.GOOS != "linux" {
			Skip("the standard library reads folders in another way on " + runtime.GOOS + ", so the pin is Linux's")
		}
		repository, err := osfs.Open(onNewDisk(medium))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(repository.Close)

		// The count is the one of a test job. go test notes each name that is opened there, to know when its cached result
		// is stale, and with -count=1, where it does not, there are 8 in 100 fewer.
		expectAllocations(fullScan, repository, 73_260)
	})

	It("fails above a pin", func() {
		failures := InterceptGomegaFailures(func() { expectAllocations(fullScan, memory, 1_000) })

		Expect(failures).To(ConsistOf(ContainSubstring("the pin is 1000")))
	})
})
