package latency_test

import (
	"context"
	"io/fs"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a timed call", func() {
	It("fails when it checked no file, since such a call is always fast", func() {
		memory, err := madeRepository(smallRepository).inMemory()
		Expect(err).NotTo(HaveOccurred())

		Expect(changedFile("CLAUDE.md").timedOn(memory)()).To(Succeed())
		Expect(changedFile("CLAUDE.md.gone").timedOn(memory)()).To(MatchError(ContainSubstring("checked no file")))
		Expect(changedFile("CLAUDE.md.gone").timedOnDisk(GinkgoT().TempDir())()).To(MatchError(ContainSubstring("checked no file")))
	})

	It("fails when the report is not complete", func() {
		memory, err := madeRepository(smallRepository).inMemory()
		Expect(err).NotTo(HaveOccurred())
		cutShort := call(func(repository fs.FS) (noshow.Report, error) {
			return noshow.Run(context.Background(), noshow.Input{FS: repository, Limits: noshow.Limits{MaxEntries: 100}})
		})

		Expect(cutShort.timedOn(memory)()).To(MatchError(ContainSubstring("not complete")))
	})

	It("fails when it misses the broken import that the edit adds", func() {
		memory, err := madeRepository(smallRepository).inMemory()
		Expect(err).NotTo(HaveOccurred())

		Expect(pendingEdit("CLAUDE.md", missingImport).finding(goneFile).timedOn(memory)()).To(Succeed())
		Expect(pendingEdit("CLAUDE.md", "# Shop\n").finding(goneFile).timedOn(memory)()).To(MatchError(ContainSubstring("no finding about docs/gone.md")))
	})
})

var _ = Describe("a budgeted call", func() {
	small := func() *memoryRepository {
		GinkgoHelper()
		memory, err := madeRepository(smallRepository).inMemory()
		Expect(err).NotTo(HaveOccurred())
		return memory
	}

	It("fails when it checked another file than its name says", func() {
		Expect(changedFile("CLAUDE.md").checking("CLAUDE.md").timedOn(small())()).To(Succeed())
		Expect(changedFile("docs/style.md").checking("CLAUDE.md").timedOn(small())()).To(MatchError(ContainSubstring("checked docs/style.md and not CLAUDE.md")))
	})

	It("fails when it scanned a repository with fewer entries than its name says", func() {
		Expect(call(fullScan).scanning(smallRepository).timedOn(small())()).To(Succeed())
		Expect(call(fullScan).scanning(mediumRepository).timedOn(small())()).To(MatchError(ContainSubstring("too few for 5000 entries")))
	})
})

var _ = Describe("what the job says of a hook that has no limit yet", func() {
	It("marks a p95 over 10 ms with the issue about it", func() {
		Expect(notHeld(runsOf(10*time.Millisecond, timedRuns))).To(Equal("reported only"))
		Expect(notHeld(runsOf(10*time.Millisecond+1, timedRuns))).To(Equal("reported only, and OVER 10 ms (#1516)"))
	})
})

var _ = Describe("a run that times calls", func() {
	It("names each budgeted call that it did not time", func() {
		calls := []timedCall{{name: "a full scan"}, {name: "a pending edit"}}

		Expect(notTimed(calls, map[string]bool{"a full scan": true, theHook: true})).To(ConsistOf("a pending edit"))
		Expect(notTimed(calls, map[string]bool{"a full scan": true, "a pending edit": true})).To(ConsistOf(theHook))
		Expect(notTimed(calls, map[string]bool{"a full scan": true, "a pending edit": true, theHook: true})).To(BeEmpty())
	})
})
