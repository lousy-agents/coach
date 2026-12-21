package doctor_test

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// largeApplyTo is frontmatter whose applyTo gives 100 values of 1 KiB, the most one entry copies.
func largeApplyTo() string {
	values := make([]string, 100)
	for i := range values {
		values[i] = fmt.Sprintf("%04d", i) + strings.Repeat("a", 1020)
	}
	return "---\napplyTo: [" + strings.Join(values, ", ") + "]\n---\n"
}

// linkFan holds the instruction file a.instructions.md with largeApplyTo, a small b.instructions.md, and n links to a
// that sort after both.
func linkFan(n int) fstest.MapFS {
	tree := fstest.MapFS{
		".github/instructions/a.instructions.md": {Data: []byte(largeApplyTo())},
		".github/instructions/b.instructions.md": {Data: []byte("---\napplyTo: b\n---\n")},
	}
	for i := range n {
		tree[fmt.Sprintf(".github/instructions/l%05d.instructions.md", i)] = link("a.instructions.md")
	}
	return tree
}

// endAfterOpen ends the run's context just after the FS call that opens at returns: the walk's own look after that
// call sees it live, and every look after that sees it ended, as a deadline that passes while the run works from what
// it already read does.
type endAfterOpen struct {
	fstest.MapFS
	at  string
	ctx *endingContext
}

func (e endAfterOpen) Open(name string) (fs.File, error) {
	if name == e.at {
		e.ctx.arm()
	}
	return e.MapFS.Open(name)
}

type endingContext struct {
	context.Context
	mu    *sync.Mutex
	armed *bool
	looks *int
}

func newEndingContext() endingContext {
	return endingContext{Context: context.Background(), mu: &sync.Mutex{}, armed: new(bool), looks: new(int)}
}

func (e endingContext) arm() {
	e.mu.Lock()
	defer e.mu.Unlock()
	*e.armed = true
}

func (e endingContext) Err() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !*e.armed {
		return nil
	}
	*e.looks++
	if *e.looks > 1 {
		return context.Canceled
	}
	return nil
}

var _ = Describe("A deadline over many agent paths that share one file (review round 2, R2-H1)", func() {
	When("the context ends after the file is read, while its applyTo entry is written at each link", func() {
		It("returns ctx.Err() and a cancelled notice, not a complete report", func() {
			ctx := newEndingContext()
			tree := endAfterOpen{MapFS: linkFan(3000), at: ".github/instructions/b.instructions.md", ctx: &ctx}

			report, err := doctor.Run(ctx, doctor.Input{FS: tree})

			Expect(err).To(MatchError(context.Canceled))
			Expect(report.Complete).To(BeFalse())
			Expect(report.Notices).To(ContainElement(notice(doctor.NoticeCancelled, ".", true, reason(doctor.ReasonCanceled))))
		})
	})

	It("looks at its context at least every longestCheckGap, the cut past max_apply_to_bytes included", Serial, func() {
		tree := linkFan(5000)
		ctx := newGapContext()

		_, err := doctor.Run(ctx, doctor.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(ctx.longestUntilNow()).To(BeNumerically("<", longestCheckGap))
	})
})

var _ = Describe("How often a run looks at its context while it reads one large agent file (CI on PR 1408)", func() {
	It("looks at least every longestCheckGap during the read of a 16 MiB file, not only once it is read", Serial, func() {
		tree := instructionTree("---\napplyTo: src\n---\n" + strings.Repeat("text\n", 16<<20/5))
		ctx := newGapContext()

		_, err := doctor.Run(ctx, doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 16 << 20}})

		Expect(err).NotTo(HaveOccurred())
		Expect(ctx.longestUntilNow()).To(BeNumerically("<", longestCheckGap))
	})
})

// valueBytes is the length of the long values the counted-work rows scan.
const valueBytes = 512 << 10

// scannedWork is the work a run counts for an instruction file whose key gives value, less the work for the same value
// under a key the library skips unread: the work of checking and scanning the value alone.
func scannedWork(value string) int {
	_, read, readErr := doctor.RunCountingWork(context.Background(), doctor.Input{FS: instructionTree("---\napplyTo: " + value + "\n---\n")})
	_, skipped, skippedErr := doctor.RunCountingWork(context.Background(), doctor.Input{FS: instructionTree("---\nname: " + value + "\n---\n")})
	Expect(readErr).NotTo(HaveOccurred())
	Expect(skippedErr).NotTo(HaveOccurred())
	return read - skipped
}

var _ = Describe("The work a run counts for a long value it reads, which sets how often it looks at its context (review round 5, R5-M2)", func() {
	DescribeTable("counts a step for each 256 bytes the control-character pass reads, and another for each 256 bytes the scan reads",
		func(value string) {
			work := scannedWork(value)

			Expect(work).To(BeNumerically(">=", valueBytes/256*7/4), "a scan that counts nothing leaves about half of this")
		},
		Entry("a double-quoted value", "\""+strings.Repeat("a", valueBytes)+"\""),
		Entry("a single-quoted value", "'"+strings.Repeat("a", valueBytes)+"'"),
		Entry("a plain value", strings.Repeat("a", valueBytes)),
		Entry("a plain item of a flow list", "["+strings.Repeat("a", valueBytes)+"]"),
	)
})
