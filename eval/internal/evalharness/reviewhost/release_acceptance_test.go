package reviewhost_test

import (
	"context"
	"slices"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

func trees(protocol map[string]any, language string) map[string]any {
	return protocol["seeds"].(map[string]any)["tasks_sha256"].(map[string]any)[language].(map[string]any)
}

var _ = Describe("The release of the confirmatory runs", func() {
	var s *study

	BeforeEach(func() { s = newStudy() })

	// refusedThenStopped runs until the runner has looked at what prepare put on the study branch, and stops it.
	refusedThenStopped := func(prepare func()) string {
		ctx, stop := context.WithCancel(context.Background())
		s.onSleep = func(n int) {
			switch n {
			case 1:
				prepare()
			case 2:
				stop()
			}
		}
		Expect(s.runner.Start(ctx)).NotTo(Succeed())
		Expect(s.confirmatory()).To(BeEmpty())
		return s.published("status.json")
	}

	It("waits five minutes between looks, and keeps waiting while there is no frozen protocol (R33)", func() {
		s.onSleep = func(n int) {
			if n == 1 {
				s.branch.commit("other work", map[string]string{"notes.md": "x"})
			}
			if n == 3 {
				s.freeze(nil)
			}
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.slept).To(HaveEach(5 * time.Minute))
		Expect(s.slept).To(HaveLen(3))
	})

	// last is the task that the seed puts last in a language, the first that a smaller sample leaves out.
	last := func(short string) string {
		order := reviewrun.BlockOrder([]string{"go-01", "go-02", "go-03", "ts-01", "ts-02", "ts-03"}, "seed")
		order = slices.DeleteFunc(order, func(id string) bool { return !strings.HasPrefix(id, short) })
		return order[len(order)-1]
	}
	// without leaves tasks of a language out, and states the counts that follow.
	without := func(p map[string]any, language string, ids ...string) {
		problems := 2
		for _, id := range ids {
			delete(trees(p, language), id)
			if !strings.HasSuffix(id, "-03") {
				problems--
			}
		}
		p["sample"].(map[string]any)["sources"].(map[string]any)[language] = map[string]any{
			"synthetic": map[string]any{"tasks": 3 - len(ids), "with_problems": problems},
		}
	}

	It("takes fewer tasks of one language, cut from the end of the seeded order, and keeps that order (R33)", func() {
		s.freezeOnce(func(p map[string]any) { without(p, "go", last("go")) })
		Expect(s.runner.Start(context.Background())).To(Succeed())
		var want []string
		for _, id := range reviewrun.BlockOrder([]string{"go-01", "go-02", "go-03", "ts-01", "ts-02", "ts-03"}, "seed") {
			if id != last("go") {
				want = append(want, "confirmatory/"+id+".1")
			}
		}
		Expect(s.confirmatory()).To(Equal(want))
	})

	It("takes a protocol without the arms that add a blind review (R33)", func() {
		s.draft["arms"] = []any{"none", "coach_hook", "coach_hook_then_blind", "blind"}
		draft, err := reviewhost.ParseProtocol(s.encode(s.draft))
		Expect(err).NotTo(HaveOccurred())
		s.runner.Draft = draft
		var arms []string
		s.work = func(_ context.Context, settings reviewrun.Settings, _ reviewrun.Block, _ func(reviewrun.Limits)) error {
			arms = settings.Arms
			return nil
		}
		s.freezeOnce(func(p map[string]any) { p["arms"] = []any{"none", "coach_hook", "blind"} })
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(arms).To(Equal([]string{"none", "coach_hook", "blind"}))
	})

	DescribeTable("does not happen for a protocol that changed anything else (R33)", func(change func(map[string]any), reason string) {
		status := refusedThenStopped(func() { s.freeze(change) })
		Expect(status).To(ContainSubstring(reason))
	},
		Entry("another value", func(p map[string]any) { p["alpha"] = 0.1 }, "alpha"),
		Entry("an unknown field", func(p map[string]any) { p["command"] = "x" }, "command"),
		Entry("an unknown field beside a permitted one", func(p map[string]any) { p["pilot"].(map[string]any)["also"] = 1 }, "pilot.also"),
		Entry("a field taken away", func(p map[string]any) { delete(p, "alpha") }, "alpha"),
		Entry("other arms", func(p map[string]any) { p["arms"] = []any{"none", "coach_tool"} }, "arms"),
		Entry("without a main arm", func(p map[string]any) { p["arms"] = []any{"none"} }, "arms"),
		Entry("tasks left out from the front of the seeded order", func(p map[string]any) {
			for _, id := range []string{"go-01", "go-02", "go-03"} {
				if id != last("go") {
					without(p, "go", id)
					return
				}
			}
		}, "end of the seeded order"),
		Entry("another order", func(p map[string]any) { p["seeds"].(map[string]any)["order"] = "x" }, "seeds.order"),
		Entry("another version of a task", func(p map[string]any) { trees(p, "go")["go-01"] = strings.Repeat("c", 64) }, "seeds.tasks_sha256.go.go-01"),
		Entry("a task the runner does not have", func(p map[string]any) { trees(p, "go")["go-09"] = strings.Repeat("c", 64) }, "seeds.tasks_sha256.go.go-09"),
		Entry("a task left out without its count", func(p map[string]any) { delete(trees(p, "go"), "go-01") }, "sample"),
		Entry("a count without the task left out", func(p map[string]any) {
			p["sample"].(map[string]any)["sources"].(map[string]any)["go"] = map[string]any{"synthetic": map[string]any{"tasks": 3, "with_problems": 1}}
		}, "sample"),
		Entry("other answer keys", func(p map[string]any) { p["seeds"].(map[string]any)["keys_sha256"] = strings.Repeat("c", 64) }, "seeds.keys_sha256"),
		Entry("more parallel runs than permitted", func(p map[string]any) { p["parallel_runs"] = 5 }, "parallel_runs"),
		Entry("no parallel runs", func(p map[string]any) { p["parallel_runs"] = 0 }, "parallel_runs"),
		Entry("another pilot", func(p map[string]any) { p["pilot"].(map[string]any)["records_sha256"] = strings.Repeat("d", 64) }, "pilot.records_sha256"),
		Entry("more tasks than there are", func(p map[string]any) {
			p["sample"].(map[string]any)["tasks_per_language"] = 4
			p["sample"].(map[string]any)["sources"].(map[string]any)["go"] = map[string]any{"synthetic": map[string]any{"tasks": 4, "with_problems": 3}}
		}, "sample"),
	)

	It("does not happen for more runs than the permission has left (R33)", func() {
		s.runner.Permission.Caps.Trials = 6 + 18 + 9 // the labelling needs ten
		Expect(refusedThenStopped(func() { s.freeze(nil) })).To(ContainSubstring("trials"))
	})

	It("does not happen while the status is not frozen (R33)", func() {
		Expect(refusedThenStopped(func() { s.freeze(func(p map[string]any) { p["status"] = "draft" }) })).To(ContainSubstring("waiting"))
	})

	It("does not happen when the tasks on this computer changed after the start (R33)", func() {
		s.runner.Unchanged = func() bool { return len(s.slept) == 0 }
		Expect(refusedThenStopped(func() { s.freeze(nil) })).To(ContainSubstring("changed after the start"))
	})

	It("does not happen from a branch that does not descend from the runner's own commit (R33)", func() {
		status := refusedThenStopped(func() {
			s.branch.git("checkout", "--quiet", "--orphan", "other")
			s.freeze(nil)
			s.branch.git("branch", "--force", studyBranch, "other")
		})
		Expect(status).To(ContainSubstring("descend"))
	})

	DescribeTable("does not happen before the hash and the commit are on the final pull request (R33)", func(arrange func(sha, commit string)) {
		status := refusedThenStopped(func() {
			sha, commit := s.freeze(nil)
			s.comments = nil
			arrange(sha, commit)
		})
		Expect(status).To(ContainSubstring("comment"))
	},
		Entry("no comment", func(string, string) {}),
		Entry("the hash alone", func(sha, _ string) { s.comment("OWNER", sha) }),
		Entry("the commit alone", func(_, commit string) { s.comment("OWNER", commit) }),
		Entry("from someone outside the repository", func(sha, commit string) { s.comment("NONE", sha+" "+commit) }),
		Entry("no pull request", func(sha, commit string) { s.comment("OWNER", sha+" "+commit); s.pulls = nil }),
	)

	It("ends the wait when too little time is left (R33)", func() {
		s.onSleep = func(int) {}
		Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("no frozen protocol")))
		Expect(s.confirmatory()).To(BeEmpty())
		Expect(s.published("status.json")).To(ContainSubstring("stopped"))
	})

	It("fetches nothing but the protocol, and runs what it started with (R33)", func() {
		s.freezeOnce(func(p map[string]any) {
			s.branch.write("eval/fixtures/review/go/go-99/task.json", "{}")
			s.branch.write("docs/evaluation/review-study/prompts/author.md", "other words")
		})
		before := s.runner.Versions.Prompts
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.published("confirmatory/go-01.author.1.1.json")).To(ContainSubstring(before["author"]))
		Expect(s.confirmatory()).To(HaveLen(6))
	})
})
