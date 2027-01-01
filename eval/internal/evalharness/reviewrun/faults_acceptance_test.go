package reviewrun_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

var _ = Describe("A process that does not finish", func() {
	DescribeTable("is a result when the method failed, and starts the block again only for a fault outside it (R29)",
		func(work agent, reason string, broken bool) {
			b := onlyAuthor(work).run()
			Expect(b.records["author"].Exit.Reason).To(Equal(reason))
			_, is := reviewrun.IsBroken(b.err)
			Expect(is).To(Equal(broken), "%v", b.err)
			if !broken {
				Expect(b.err).NotTo(HaveOccurred())
			}
			if !broken {
				Expect(b.records).To(HaveKey("none"), "the block goes on")
			}
		},
		Entry("too many turns", scripted(call("s", 1), failed("error_max_turns", "max_turns", "null")), "turn_cap", false),
		Entry("a crash without a result", scripted(call("s", 1)), "crashed", false),
		Entry("a refusal", scripted(strings.Replace(done("s", 1), `"stop_reason":"end_turn"`, `"stop_reason":"refusal"`, 1)), "refused", false),
		Entry("the plan's limit, by status", scripted(failed("success", "api_error", "429")), "usage_limit", true),
		Entry("the plan's limit, by the limits event", scripted(planUsage("rejected", 1, 1798762142, false), failed("success", "api_error", "null")), "usage_limit", true),
		Entry("an overloaded server", scripted(failed("success", "api_error", "529")), "harness_error", true),
		Entry("a lost connection", scripted(failed("success", "api_error", "null")), "harness_error", true),
	)

	It("stops at the token cap, counting every kind (R29)", func() {
		stopped := false
		b := onlyAuthor(func(ctx context.Context, _ visit, box *standInBox, out io.Writer) (reviewrun.ExitCode, error) {
			box.files["/work/session/projects/log.jsonl"] = "transcript"
			for range 3 {
				fmt.Fprint(out, call("s", 50))
				if ctx.Err() != nil {
					stopped = true
					return reviewrun.ExitCode{}, context.Cause(ctx)
				}
			}
			fmt.Fprint(out, done("s", 3))
			return exited, nil
		})
		b.settings.Caps.Tokens = 2000
		b.run()
		Expect(stopped).To(BeTrue())
		Expect(b.records["author"].Exit.Reason).To(Equal("token_cap"))
		Expect(b.err).NotTo(HaveOccurred())
	})

	It("stops at once when paid usage begins, and starts the block again (R29)", func() {
		b := onlyAuthor(func(ctx context.Context, _ visit, _ *standInBox, out io.Writer) (reviewrun.ExitCode, error) {
			fmt.Fprint(out, planUsage("allowed", 1, 1798762142, true))
			return reviewrun.ExitCode{}, context.Cause(ctx)
		}).run()
		Expect(b.broken().Reason).To(Equal("usage_limit"))
	})

	It("names a refused login, because no later run could succeed (R29)", func() {
		b := onlyAuthor(scripted(failed("success", "api_error", "401"))).run()
		Expect(b.broken()).To(MatchError(reviewrun.ErrLogin))
	})

	It("is a fault when the box itself fails, and no later step runs (R29)", func() {
		b := onlyAuthor(func(context.Context, visit, *standInBox, io.Writer) (reviewrun.ExitCode, error) {
			return reviewrun.ExitCode{}, errors.New("the container stopped")
		}).run()
		Expect(b.broken().Reason).To(Equal("harness_error"))
		Expect(b.order).To(Equal([]string{"author"}))
	})

	It("in a review leaves the review's findings as they are, and nobody acts on them (R29)", func() {
		diligent := newDiligent()
		b := newBlock(func(ctx context.Context, v visit, box *standInBox, out io.Writer) (reviewrun.ExitCode, error) {
			if v.role() != "review" {
				return diligent.work(ctx, v, box, out)
			}
			box.files["/work/out/findings.jsonl"] = "{}\n"
			fmt.Fprint(out, call("s", 1), failed("error_max_turns", "max_turns", "null"))
			return exited, nil
		})
		b.settings.Arms = []string{"blind"}
		b.run()
		Expect(b.err).NotTo(HaveOccurred())
		record := b.records["blind"]
		Expect(record.Exit.Reason).To(Equal("turn_cap"))
		Expect(record.Processes).To(HaveLen(1))
		findings, _ := record.Findings.Value()
		Expect(findings).To(HaveLen(1))
	})
})

var _ = Describe("The plan's usage", func() {
	It("is passed on from the fullest window, with the time it resets", func() {
		b := onlyAuthor(scripted(planUsage("allowed", 0.72, 1798762142, false), call("s", 1), done("s", 1))).run()
		Expect(b.limits).NotTo(BeEmpty())
		Expect(b.limits[0].Used).To(BeNumerically("~", 0.72))
		Expect(b.limits[0].ResetsAt).To(Equal(time.Unix(1798762142, 0).UTC()))
		Expect(b.limits[0].Rejected).To(BeFalse())
	})
})

var _ = Describe("The answer key", func() {
	It("is searched for in every process's box before its agent starts (R40)", func() {
		for _, role := range []string{"author", "review", "act", "review_and_act"} {
			b := newBlock(newDiligent().work)
			b.sandbox.spoil = func(at string, box *standInBox) {
				if at == role {
					box.files["/work/repo/notes.txt"] = "see go-sample for more"
				}
			}
			b.run()
			Expect(b.broken().Error()).To(ContainSubstring("the answer key can be read"), role)
			for _, v := range b.sandbox.visits {
				Expect(v.role()).NotTo(Equal(role), "no %s may start", role)
			}
		}
	})

	It("is not mistaken for what the task gives the agent anyway (R40)", func() {
		b := newBlock(newDiligent().work)
		b.sandbox.spoil = func(at string, box *standInBox) {
			if at == "review" {
				box.files["/work/repo/copy.txt"] = box.files["/work/repo/internal/service/service.go"]
				Expect(box.files["/work/repo/copy.txt"]).NotTo(BeEmpty())
			}
		}
		Expect(b.run().err).NotTo(HaveOccurred())
	})
})

var _ = Describe("The login token", func() {
	It("reaches the agent's standard input and nothing else (R24)", func() {
		b := newBlock(newDiligent().work).run()
		for _, v := range b.sandbox.visits {
			Expect(v.token).To(Equal(token))
			Expect(strings.Join(v.args, " ") + v.prompt).NotTo(ContainSubstring(token))
		}
		Expect(fmt.Sprintf("%v %+v %#v", b.settings, b.settings, b.settings)).NotTo(ContainSubstring(token))
	})

	It("in the agent's files stops the block before a copy is kept (R36)", func() {
		diligent := newDiligent()
		b := newBlock(func(ctx context.Context, v visit, box *standInBox, out io.Writer) (reviewrun.ExitCode, error) {
			box.files["/work/repo/leak.txt"] = "x" + v.token
			return diligent.work(ctx, v, box, out)
		}).run()
		Expect(b.broken().Error()).To(ContainSubstring("login token"))
		Expect(b.broken().Error()).NotTo(ContainSubstring(token))
		Expect(b.sandbox.visits).To(HaveLen(1))
	})
})
