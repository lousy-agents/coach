package noshow_test

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// largeRulePaths is frontmatter whose paths gives 60 patterns of 1 KiB, near the most that Claude Code reads.
func largeRulePaths() string {
	values := make([]string, 60)
	for i := range values {
		values[i] = fmt.Sprintf("%04d", i) + strings.Repeat("a", 1020)
	}
	return "---\npaths: [" + strings.Join(values, ", ") + "]\n---\n"
}

// linkFan holds the rule a.md with largeRulePaths, a small b.md, and n links to a that sort after both.
func linkFan(n int) fstest.MapFS {
	tree := fstest.MapFS{".claude/rules/a.md": file(largeRulePaths()), ".claude/rules/b.md": file("---\npaths: b\n---\n")}
	for i := range n {
		tree[fmt.Sprintf(".claude/rules/l%05d.md", i)] = link("a.md")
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
	When("the context ends after the file is read, while its paths are written at each link", func() {
		It("returns ctx.Err() and a cancelled notice, not a complete report", func() {
			ctx := newEndingContext()
			tree := endAfterOpen{MapFS: linkFan(3000), at: ".claude/rules/b.md", ctx: &ctx}

			report, err := noshow.Run(ctx, noshow.Input{FS: tree})

			Expect(err).To(MatchError(context.Canceled))
			Expect(report.Complete).To(BeFalse())
			Expect(report.Notices).To(ContainElement(notice(noshow.NoticeCancelled, ".", true, reason(noshow.ReasonCanceled))))
		})
	})

	It("looks at its context at least every longestCheckGap, the cut past max_rule_paths_bytes included", Serial, func() {
		tree := linkFan(5000)

		gap := longestGap(func(ctx context.Context) {
			_, err := noshow.Run(ctx, noshow.Input{FS: tree})
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(gap).To(BeNumerically("<", longestCheckGap))
	})
})

var _ = Describe("How often a run looks at its context while it reads one large agent file (CI on PR 1408)", func() {
	It("looks at least every longestCheckGap during the read of a 16 MiB file, not only once it is read", Serial, func() {
		tree := instructionTree("---\napplyTo: src\n---\n" + strings.Repeat("text\n", 16<<20/5))

		gap := longestGap(func(ctx context.Context) {
			_, err := noshow.Run(ctx, noshow.Input{FS: tree, Limits: noshow.Limits{MaxFileBytes: 16 << 20}})
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(gap).To(BeNumerically("<", longestCheckGap))
	})
})

// valueBytes is the length of the long values the counted-work rows scan.
const valueBytes = 512 << 10

// scannedWork is the work a run counts for an instruction file whose key gives value, less the work for the same value
// under a key the library skips unread: the work of checking and scanning the value alone.
func scannedWork(value string) int {
	_, read, readErr := noshow.RunCountingWork(context.Background(), noshow.Input{FS: instructionTree("---\napplyTo: " + value + "\n---\n")})
	_, skipped, skippedErr := noshow.RunCountingWork(context.Background(), noshow.Input{FS: instructionTree("---\nname: " + value + "\n---\n")})
	Expect(readErr).NotTo(HaveOccurred())
	Expect(skippedErr).NotTo(HaveOccurred())
	return read - skipped
}

var _ = Describe("The work a run counts for a long value it reads, which sets how often it looks at its context (review round 5, R5-M2)", func() {
	DescribeTable("counts a step for each 256 bytes it reads",
		func(value string) {
			work := scannedWork(value)

			Expect(work).To(BeNumerically(">=", valueBytes/256))
		},
		Entry("a double-quoted value", "\""+strings.Repeat("a", valueBytes)+"\""),
		Entry("a single-quoted value", "'"+strings.Repeat("a", valueBytes)+"'"),
		Entry("a plain value", strings.Repeat("a", valueBytes)),
		Entry("a plain item of a flow list", "["+strings.Repeat("a", valueBytes)+"]"),
	)
})
