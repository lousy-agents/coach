package reviewrun_test

import (
	"context"
	"fmt"
	"io"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

func scripted(events ...string) agent {
	return func(_ context.Context, _ visit, b *standInBox, out io.Writer) (reviewrun.ExitCode, error) {
		b.files["/work/session/projects/log.jsonl"] = "transcript"
		for _, event := range events {
			if _, err := io.WriteString(out, event); err != nil {
				return reviewrun.ExitCode{}, err
			}
		}
		return exited, nil
	}
}

func onlyAuthor(work agent) *block {
	b := newBlock(work)
	b.settings.Arms = []string{"none"}
	return b
}

var _ = Describe("Tokens", func() {
	It("are kept by kind after a normal exit, with the final output count of every call (R25)", func() {
		b := onlyAuthor(scripted(call("s", 40), call("s", 60), done("s", 2))).run()
		Expect(b.err).NotTo(HaveOccurred())
		process := b.records["author"].Processes[0]

		total := process.Usage[0].SessionTotal
		Expect(known(total.UncachedInput)).To(BeEquivalentTo(20))
		Expect(known(total.CacheWrite)).To(BeEquivalentTo(200))
		Expect(known(total.CacheWrite1h)).To(BeEquivalentTo(200))
		Expect(known(total.CacheRead)).To(BeEquivalentTo(2000))
		Expect(known(total.Output)).To(BeEquivalentTo(100))
		Expect(process.Calls).To(HaveLen(2))
		Expect(known(process.Calls[0].Tokens.Output)).To(BeEquivalentTo(40), "not the 1 that the call started with")
		Expect(known(process.Calls[1].Tokens.Output)).To(BeEquivalentTo(60))
	})

	It("of a continued session are its total with the parent's total beside it (R25)", func() {
		b := newBlock(newDiligent().work).run()
		Expect(b.err).NotTo(HaveOccurred())
		author, act := b.records["author"].Processes[0], b.records["blind"].Processes[1]
		Expect(act.Usage[0].BeforeProcess).To(Equal(author.Usage[0].SessionTotal))
		Expect(known(act.Usage[0].SessionTotal.Output) - known(act.Usage[0].BeforeProcess.Output)).To(BeEquivalentTo(50))
		review := b.records["blind"].Processes[0]
		Expect(known(review.Usage[0].BeforeProcess.Output)).To(BeZero(), "a reviewer starts a session of its own")
	})

	It("are unknown and not low after a kill (R25)", func() {
		b := onlyAuthor(func(ctx context.Context, _ visit, box *standInBox, out io.Writer) (reviewrun.ExitCode, error) {
			box.files["/work/session/projects/log.jsonl"] = "transcript"
			fmt.Fprint(out, call("s", 50))
			<-ctx.Done()
			return reviewrun.ExitCode{}, context.Cause(ctx)
		})
		b.settings.Caps.Timeout = 20 * time.Millisecond
		b.run()
		process := b.records["author"].Processes[0]
		Expect(process.Exit.Reason).To(Equal("timeout"))
		_, is := process.Usage[0].SessionTotal.Output.Value()
		Expect(is).To(BeFalse())
		_, is = process.Usage[0].SessionTotal.UncachedInput.Value()
		Expect(is).To(BeFalse())
	})

	It("of a call that was cut off have no output count (R25)", func() {
		start, _, _ := cutLine(call("s", 50))
		b := onlyAuthor(scripted(start, done("s", 1))).run()
		_, is := b.records["author"].Processes[0].Calls[0].Tokens.Output.Value()
		Expect(is).To(BeFalse())
	})

	It("record the gap since the continued session's last call (R25)", func() {
		b := newBlock(newDiligent().work).run()
		Expect(b.records["blind"].Processes[0].PromptCacheGapMS).To(BeNil())
		gap := b.records["blind"].Processes[1].PromptCacheGapMS
		Expect(known(*gap)).To(BeNumerically(">", 0))
	})
})

var _ = Describe("Coach's runs", func() {
	It("by the hook are timed one by one, each with the message the agent was shown (R26)", func() {
		b := newBlock(newDiligent().work).run()
		Expect(b.err).NotTo(HaveOccurred())
		process := b.records["author_with_hook"].Processes[0]
		Expect(process.CoachRuns).To(HaveLen(2))
		first, second := process.CoachRuns[0], process.CoachRuns[1]
		Expect(first.Trigger).To(Equal("hook"))
		Expect(first.Output).To(Equal("coach found 1 new finding(s)"))
		Expect(known(first.ExitCode)).To(BeEquivalentTo(2))
		Expect(known(first.DurationMS)).To(BeEquivalentTo(1000), "one tick of the clock between its two events")
		Expect(second.StartedAt).To(BeTemporally(">", first.StartedAt))
		Expect(known(second.ExitCode)).To(BeZero())
	})

	It("by the hook come with the tree as the first one saw it (R26)", func() {
		b := newBlock(newDiligent().work).run()
		trees := b.records["author_with_hook"].Trees
		Expect(trees).To(HaveLen(2))
		Expect(trees[0].At).To(Equal("review"))
		Expect(trees[0].Diff).To(Equal("tree at the hook\n"))
	})

	It("by the author with the tool are recorded with their time and output (R26)", func() {
		b := newBlock(newDiligent().work).run()
		runs := b.records["coach_tool"].Processes[0].CoachRuns
		Expect(runs).To(HaveLen(1))
		Expect(runs[0].Trigger).To(Equal("agent"))
		Expect(known(runs[0].DurationMS)).To(BeEquivalentTo(125))
		Expect(runs[0].Output).To(Equal("coach 0.18.0"))
	})

	DescribeTable("are counted against the number the documented hook makes (R39)", func(events []string, want int, broken bool) {
		b := newBlock(scripted(append(append([]string{call("s", 1)}, events...), done("s", 1))...))
		b.settings.Arms = []string{"coach_hook"}
		b.run()
		record := b.records["author_with_hook"]
		Expect(*record.Processes[0].ExpectedHookRuns).To(Equal(want))
		_, is := reviewrun.IsBroken(b.err)
		Expect(is).To(Equal(broken))
	},
		Entry("one run when it lets the agent stop", []string{hookRun("s", "a", 0, "")}, 1, false),
		Entry("two when it sends the agent back", []string{hookRun("s", "a", 2, "x"), hookRun("s", "b", 0, "")}, 2, false),
		Entry("none, which is a fault", []string{}, 1, true),
		Entry("one after a finding, which is a fault", []string{hookRun("s", "a", 2, "x")}, 2, true),
		Entry("two without a finding, which is a fault", []string{hookRun("s", "a", 0, ""), hookRun("s", "b", 0, "")}, 1, true),
	)

	It("are expected in no process without the hook, and one there is a fault (R39)", func() {
		b := onlyAuthor(scripted(call("s", 1), hookRun("s", "a", 0, ""), done("s", 1))).run()
		Expect(*b.records["author"].Processes[0].ExpectedHookRuns).To(BeZero())
		Expect(b.broken().Step).To(Equal("author"))
	})
})

var _ = Describe("The findings list", func() {
	It("keeps every line as written, with the time it was first seen (R42)", func() {
		agent := newDiligent()
		agent.findings = "{\"file\":\"a.go\",\"line\":1}\n\nnot JSON\n"
		b := newBlock(agent.work).run()
		Expect(b.err).NotTo(HaveOccurred())
		findings, is := b.records["blind"].Findings.Value()
		Expect(is).To(BeTrue())
		Expect(findings).To(HaveLen(2))
		Expect(findings[0]).To(Equal(reviewrecords.Finding{At: time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC), Text: `{"file":"a.go","line":1}`}))
		Expect(findings[1].Text).To(Equal("not JSON"))
		Expect(findings[1].At).To(Equal(b.records["blind"].Processes[0].EndedAt), "no later time was logged for it")
	})

	It("that is empty is a review that found nothing, and the author is not asked to act (R42)", func() {
		agent := newDiligent()
		agent.findings = ""
		b := newBlock(agent.work).run()
		Expect(b.err).NotTo(HaveOccurred())
		findings, is := b.records["blind"].Findings.Value()
		Expect(is).To(BeTrue())
		Expect(findings).To(BeEmpty())
		Expect(b.records["blind"].Processes).To(HaveLen(1))
	})

	It("that was never written is unknown, and not a review that found nothing (R42)", func() {
		b := newBlock(func(ctx context.Context, v visit, box *standInBox, out io.Writer) (reviewrun.ExitCode, error) {
			box.files["/work/session/projects/log.jsonl"] = "transcript"
			fmt.Fprint(out, call("s", 1), done("s", 1))
			return exited, nil
		})
		b.settings.Arms = []string{"blind"}
		b.run()
		Expect(b.err).NotTo(HaveOccurred())
		_, is := b.records["blind"].Findings.Value()
		Expect(is).To(BeFalse())
		Expect(b.records["blind"].Exit.Reason).To(Equal("completed"))
	})
})
