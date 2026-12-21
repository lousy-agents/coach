package doctor_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// deepIgnoredFile is a file nine folders deep, as deep as the default max_depth lets the walk go.
var deepIgnoredFile = strings.Repeat("a/", 9) + "f.md"

// patternWork returns the walk's steps over a tree holding deepIgnoredFile and a root .gitignore of the one line.
func patternWork(line string) int {
	tree := ignoreTree(map[string]string{".gitignore": line + "\n"}, deepIgnoredFile)

	_, steps, err := doctor.RunCountingWork(context.Background(), doctor.Input{FS: tree})

	Expect(err).NotTo(HaveOccurred())
	return steps
}

var _ = Describe("The cost of matching one .gitignore line (review round 1, H1)", func() {
	It("counts each step of a wildcard match as the run's work, so the run's deadline is checked inside a match", func() {
		literal := patternWork("zzz")

		chained := patternWork(strings.Repeat("**/a/", 9) + "zzz")

		Expect(chained).To(BeNumerically(">=", literal+50))
	})

	It("matches a chain of **/ of any length with the work of one **/, beyond the work of reading the line", func() {
		one := patternWork("**/zzz")
		long := strings.Repeat("**/", 60_000) + "zzz"

		short := strings.Repeat("**/", 100) + "zzz"

		Expect(patternWork(short)).To(BeNumerically("<=", one+readWork(short)+2))
		Expect(patternWork(long)).To(BeNumerically("<=", one+readWork(long)+2))
	})

	It("does work that grows with the chain no faster than the chain times the path", func() {
		work := func(n int) int { return patternWork(strings.Repeat("**/a/", n) + "zzz") }

		Expect(work(18)).To(BeNumerically("<=", 2*work(9)+len(deepIgnoredFile)))
		Expect(work(36)).To(BeNumerically("<=", work(18)+len(deepIgnoredFile)))
	})

	It("looks at the run's context at least once every 1,024 steps, however the steps are counted (review round 2, R2-H1a)", func() {
		tree := flatIgnoreTree("*.tmp", 3_000)
		calls := &errCalls{after: 1 << 30}

		_, steps, err := doctor.RunCountingWork(calls.context(), doctor.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(calls.calls).To(BeNumerically(">=", steps/1024))
	})

	It("counts reading and compiling each .gitignore as work, so the deadline is checked while one is read (review rounds 3 and 4)", func() {
		for _, line := range []string{"x[" + strings.Repeat("[:", 32<<10) + "x]", "[" + strings.Repeat("ab", 32<<10) + "]", strings.Repeat("a/", 32<<10)} {
			Expect(workOver(flatIgnoreTree(line, 1))).To(BeNumerically(">=", readWork(line)-2), "%.8q", line)
		}
	})

	It("compiles a bracket of many [: in time that grows with its length, not its square (review rounds 3 and 4)", func() {
		work := func(n int) int { return workOver(flatIgnoreTree("x["+strings.Repeat("[:", n)+"x]", 1)) }

		Expect(work(16_000)).To(BeNumerically("<=", 2*work(8_000)+8))
	})

	It("counts the bytes a [: that names no class scans as work, so a scan done again would show (review round 5, R5-L4)", func() {
		line := "x[" + strings.Repeat("[:", 16_000) + "x]"

		Expect(workOver(flatIgnoreTree(line, 1))).To(BeNumerically(">=", 3*(len(line)+1)/16-8))
	})

	It("rejects a pattern longer than the path in one step, without matching it (review round 5, R5-L2)", func() {
		files := 10
		line := strings.Repeat("*?", 32<<10)

		extra := workOver(flatIgnoreTree(line, files)) - workOver(flatIgnoreTree("zzz", files))

		Expect(extra).To(BeNumerically("<=", readWork(line)+2*files))
	})

	It("keeps the memo that bounds a chain of **/ against a deep path (review round 4, R4-M2)", func() {
		work := func(n int) int {
			tree := ignoreTree(map[string]string{".gitignore": strings.Repeat("**/a/", n) + "zzz\n"}, strings.Repeat("a/", 60)+"f.md")
			_, steps, err := doctor.RunCountingWork(context.Background(), doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 64}})
			Expect(err).NotTo(HaveOccurred())
			return steps
		}

		Expect(work(20)).To(BeNumerically("<=", 6*work(10)))
	})

	It("reads each pattern once, so matching it against more entries adds the same small work per entry (review round 3, R3-H1)", func() {
		line := "x[" + strings.Repeat("[:", 32<<10) + "x]"

		few, many := workOver(flatIgnoreTree(line, 50)), workOver(flatIgnoreTree(line, 1_050))

		Expect(many - few).To(BeNumerically("<=", 1_000*8))
	})

	DescribeTable("ends a run with one hostile 1 MiB line over 3,000 entries at the run's deadline (review rounds 2 and 3)",
		func(line string) {
			expectEndsAtDeadline(flatIgnoreTree(line, 3_000))
		},
		Entry("a chain of **/", strings.Repeat("**/", 1<<20/3)+"zzz"),
		Entry("a ? and a long literal", "?"+strings.Repeat("a", 1<<20)),
		Entry("a bracket of a million bytes", "["+strings.Repeat("a", 1<<20)+"]"),
		Entry("half a million *a", strings.Repeat("*a", 1<<19)),
		Entry("a ? and a run of a million stars", "?"+strings.Repeat("*", 1<<20)+"b"),
		Entry("a bracket of half a million [: that name no class", "?[x"+strings.Repeat("[:", 1<<19)+"x]"),
		Entry("a ** and a bracket of half a million [:", "**[x"+strings.Repeat("[:", 1<<19)+"x]"),
		Entry("a bracket of many classes", "?["+strings.Repeat("[:alpha:]", 1<<20/9)+"]"),
	)
})

var _ = Describe("A run whose .gitignore takes far longer to apply than its deadline (review round 4, R4-L6)", func() {
	It("stops at the deadline with the deadline's error and an incomplete report", func() {
		tree := flatIgnoreTree(strings.Repeat("?\n", 1<<19-1), 200)
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		deadline, _ := ctx.Deadline()

		report, err := doctor.Run(ctx, doctor.Input{FS: tree})

		Expect(time.Now()).To(BeTemporally("<", deadline.Add(deadlineSlack)))
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(report.Complete).To(BeFalse())
	})
})

// flatIgnoreTree is a folder of files f0000 onward beside a root .gitignore of the one line.
func flatIgnoreTree(line string, files int) fstest.MapFS {
	tree := fstest.MapFS{".gitignore": gitignore(line + "\n")}
	for i := range files {
		tree[fmt.Sprintf("x%04d", i)] = &fstest.MapFile{}
	}
	return tree
}

func workOver(tree fstest.MapFS) int {
	_, steps, err := doctor.RunCountingWork(context.Background(), doctor.Input{FS: tree})
	Expect(err).NotTo(HaveOccurred())
	return steps
}

// deadlineSlack is how long past its deadline a run may take to return: the run looks at its context once every
// 1,024 steps of bounded work, and a loaded CI machine running with the race detector is slow. Far shorter than the
// seconds a cost bug costs (review round 3, R3-L1).
const deadlineSlack = 450 * time.Millisecond

// expectEndsAtDeadline runs over tree with a 50 ms deadline and expects it back within deadlineSlack of it: with the
// deadline's error and an incomplete report, or with no error only if it returned before the deadline had long passed.
func expectEndsAtDeadline(tree fstest.MapFS) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	deadline, _ := ctx.Deadline()

	report, err := doctor.Run(ctx, doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 4 << 20}})

	returned := time.Now()
	Expect(returned).To(BeTemporally("<", deadline.Add(deadlineSlack)))
	if err != nil {
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(report.Complete).To(BeFalse())
		return
	}
	Expect(returned).To(BeTemporally("<", deadline.Add(deadlineSlack/3)), "a run that ends well past its deadline reports it")
}

// readWork is the least work reading and compiling a .gitignore of the one line counts: a step for each
// readBytesPerStep bytes read and again for each compiled, 16 bytes each.
func readWork(line string) int {
	return 2 * (len(line) + 1) / 16
}
