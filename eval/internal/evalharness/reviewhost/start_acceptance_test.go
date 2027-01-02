package reviewhost_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

type listing struct {
	RecordsSHA256 string `json:"records_sha256"`
	Files         []struct {
		Name   string `json:"name"`
		SHA256 string `json:"sha256"`
	} `json:"files"`
	Blocks []struct {
		BlockID  string `json:"block_id"`
		Status   string `json:"status"`
		Attempts []struct {
			Outcome string `json:"outcome"`
			Step    string `json:"step"`
		} `json:"attempts"`
	} `json:"blocks"`
	HeldBack map[string]int `json:"held_back"`
}

func (s *study) listing(phase string) listing {
	GinkgoHelper()
	var read listing
	Expect(json.Unmarshal([]byte(s.published(phase+"-blocks.json")), &read)).To(Succeed())
	return read
}

func broken(reason string) error {
	return &reviewrun.Broken{Step: "blind", Reason: reason, Cause: errors.New("invented cause in /somewhere")}
}

var _ = Describe("An unattended run", func() {
	var s *study

	BeforeEach(func() { s = newStudy() })

	It("runs the pilot, waits for the frozen protocol, runs its blocks and publishes both (R29)", func() {
		s.freezeOnce(nil)
		Expect(s.runner.Start(context.Background())).To(Succeed())

		Expect(s.started[:2]).To(ConsistOf("pilot/go-p1.1", "pilot/ts-p1.1"))
		Expect(s.confirmatory()).To(ConsistOf("confirmatory/go-01.1", "confirmatory/go-02.1", "confirmatory/go-03.1",
			"confirmatory/ts-01.1", "confirmatory/ts-02.1", "confirmatory/ts-03.1"))
		Expect(s.listing("pilot").Files).To(HaveLen(2))
		final := s.listing("confirmatory")
		Expect(final.Files).To(HaveLen(6))
		Expect(final.RecordsSHA256).To(HaveLen(64))
		for _, block := range final.Blocks {
			Expect(block.Status).To(Equal("finished"))
		}
		Expect(s.published("status.json")).To(ContainSubstring(`"done"`))
	})

	It("cites the frozen protocol in every confirmatory record, and the draft in the pilot's (R29)", func() {
		var frozen string
		s.onSleep = func(n int) {
			if n == 1 {
				frozen, _ = s.freeze(nil)
			}
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.published("confirmatory/go-01.author.1.1.json")).To(ContainSubstring(frozen))
		Expect(s.published("pilot/go-p1.author.1.1.json")).To(ContainSubstring(s.runner.Draft.SHA256))
	})

	It("runs the blocks in the order of the protocol's seed, Go and TypeScript in turn (R30)", func() {
		s.freezeOnce(nil)
		Expect(s.runner.Start(context.Background())).To(Succeed())
		want := []string{}
		for _, id := range seededOrder() {
			want = append(want, "confirmatory/"+id+".1")
		}
		Expect(s.confirmatory()).To(Equal(want))
	})

	It("runs as many blocks side by side as the protocol says, and no more (R29)", func() {
		s.work = func(context.Context, reviewrun.Settings, reviewrun.Block, func(reviewrun.Limits)) error {
			time.Sleep(20 * time.Millisecond)
			return nil
		}
		s.onSleep = func(n int) {
			if n == 1 {
				s.most = 0
				s.freeze(func(p map[string]any) { p["parallel_runs"] = 3 })
			}
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.most).To(Equal(3))
	})

	It("prints counts only, never a result by arm (R29)", func() {
		s.freezeOnce(nil)
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(string(s.said.Contents())).To(ContainSubstring("2 of 2 blocks finished"))
		Expect(string(s.said.Contents())).NotTo(MatchRegexp("blind|coach_hook|coach_tool"))
	})

	Describe("a block that breaks", func() {
		It("starts again whole, at most five times, and is then listed as failed without stopping the rest (R29)", func() {
			s.work = func(_ context.Context, _ reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits)) error {
				if block.Task.ID == "go-p1" {
					return broken("harness_error")
				}
				return nil
			}
			s.runner.PilotOnly = true
			Expect(s.runner.Start(context.Background())).To(Succeed())
			Expect(s.started).To(ConsistOf("pilot/go-p1.1", "pilot/go-p1.2", "pilot/go-p1.3", "pilot/go-p1.4", "pilot/go-p1.5", "pilot/go-p1.6", "pilot/ts-p1.1"))
			for _, block := range s.listing("pilot").Blocks {
				if block.BlockID == "go-p1" {
					Expect(block.Status).To(Equal("failed"))
					Expect(block.Attempts).To(HaveLen(6))
					Expect(block.Attempts[0].Outcome).To(Equal("harness_error"))
				}
			}
			Expect(s.published("pilot-blocks.json")).NotTo(ContainSubstring("somewhere"), "a cause can name private paths")
		})

		It("that finishes on a later try is finished, and its broken tries stay listed (R29)", func() {
			s.work = func(_ context.Context, _ reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits)) error {
				if block.Attempt == 1 {
					return broken("harness_error")
				}
				return nil
			}
			s.runner.PilotOnly = true
			Expect(s.runner.Start(context.Background())).To(Succeed())
			for _, block := range s.listing("pilot").Blocks {
				Expect(block.Status).To(Equal("finished"))
				Expect(block.Attempts).To(HaveLen(2))
			}
		})

		It("waits for the network before it starts again (R29)", func() {
			offline := 3
			s.runner.Online = func(context.Context) bool { offline--; return offline < 0 }
			s.work = func(_ context.Context, _ reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits)) error {
				if block.Attempt == 1 && block.Task.ID == "go-p1" {
					return broken("harness_error")
				}
				return nil
			}
			s.runner.PilotOnly = true
			Expect(s.runner.Start(context.Background())).To(Succeed())
			Expect(len(s.slept)).To(BeNumerically(">=", 3))
		})
	})

	It("after a crash goes on from the last finished block, and never runs a finished one again (R29)", func() {
		ctx, crash := context.WithCancel(context.Background())
		s.work = func(ctx context.Context, _ reviewrun.Settings, _ reviewrun.Block, _ func(reviewrun.Limits)) error {
			if len(s.started) == 2 {
				crash()
				return broken("harness_error")
			}
			return nil
		}
		Expect(s.runner.Start(ctx)).NotTo(Succeed())
		first := strings.TrimSuffix(s.started[0], ".1")
		second := strings.TrimSuffix(s.started[1], ".1")

		s.work = nil
		s.runner.PilotOnly = true
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.started).To(Equal([]string{first + ".1", second + ".1", second + ".2"}))
	})

	It("does not go on from another version of itself (R29)", func() {
		s.runner.PilotOnly = true
		Expect(s.runner.Start(context.Background())).To(Succeed())
		s.runner.Commit = strings.Repeat("9", 40)
		Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("another version")))
	})

	It("does not start while another one runs (R29)", func() {
		s.work = func(context.Context, reviewrun.Settings, reviewrun.Block, func(reviewrun.Limits)) error {
			other := *s.runner
			Expect(other.Start(context.Background())).To(MatchError(ContainSubstring("already running")))
			return nil
		}
		s.runner.PilotOnly = true
		Expect(s.runner.Start(context.Background())).To(Succeed())
	})

	Describe("the clock", func() {
		BeforeEach(func() { s.runner.Permission.Caps.RunHours = 24 })

		It("starts no block after the last start, and then labels and ends (R29)", func() {
			s.onSleep = func(n int) {
				if n == 1 {
					s.freeze(nil)
				}
			}
			s.work = func(_ context.Context, settings reviewrun.Settings, _ reviewrun.Block, _ func(reviewrun.Limits)) error {
				if settings.Phase == "confirmatory" && len(s.confirmatory()) == 2 {
					s.clock = noon.Add(6 * time.Hour)
				}
				return nil
			}
			Expect(s.runner.Start(context.Background())).To(Succeed())
			Expect(s.confirmatory()).To(HaveLen(2))
			Expect(s.labels).NotTo(BeEmpty())
			Expect(s.published("status.json")).To(And(ContainSubstring(`"done"`), ContainSubstring("last_start")))
			Expect(s.listing("confirmatory").Files).To(HaveLen(2))
		})

		It("stops the open blocks at the end, and does not start them again (R29)", func() {
			s.onSleep = func(n int) {
				if n == 1 {
					s.freeze(nil)
				}
			}
			s.draft["clock"].(map[string]any)["stop_open_runs"] = "2027-01-01T18:00:00Z"
			s.runner.Draft = s.parse()
			s.work = func(ctx context.Context, settings reviewrun.Settings, _ reviewrun.Block, _ func(reviewrun.Limits)) error {
				if settings.Phase == "pilot" {
					return nil
				}
				if len(s.confirmatory()) == 1 {
					s.clock = noon.Add(6*time.Hour - 20*time.Second)
					return nil
				}
				<-ctx.Done()
				s.clock = noon.Add(6*time.Hour + 2*time.Second)
				return broken("harness_error")
			}
			Expect(s.runner.Start(context.Background())).To(Succeed())
			Expect(s.confirmatory()).To(HaveLen(2))
			statuses := []string{}
			for _, block := range s.listing("confirmatory").Blocks {
				statuses = append(statuses, block.Status)
			}
			Expect(statuses).To(ConsistOf("finished", "unfinished"))
		})

		It("does not wait for a reset of the plan's usage that comes after the last start (R29)", func() {
			s.freezeOnce(nil)
			s.work = func(_ context.Context, settings reviewrun.Settings, _ reviewrun.Block, limits func(reviewrun.Limits)) error {
				if settings.Phase == "confirmatory" {
					limits(reviewrun.Limits{Used: 0.9, ResetsAt: noon.Add(7 * time.Hour)})
				}
				return nil
			}
			Expect(s.runner.Start(context.Background())).To(Succeed())
			Expect(s.confirmatory()).To(HaveLen(1))
			Expect(s.published("status.json")).To(ContainSubstring("last_start"))
		})
	})

	It("pushes the records of each block when it ends (R29)", func() {
		s.freezeOnce(nil)
		s.work = func(_ context.Context, settings reviewrun.Settings, _ reviewrun.Block, _ func(reviewrun.Limits)) error {
			if runs := s.confirmatory(); settings.Phase == "confirmatory" && len(runs) == 2 {
				first := strings.TrimSuffix(strings.TrimPrefix(runs[0], "confirmatory/"), ".1")
				Expect(s.published("confirmatory/" + first + ".author.1.1.json")).NotTo(BeEmpty())
			}
			return nil
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
	})

	Describe("the plan's usage", func() {
		report := func(used float64, resets time.Duration) func(context.Context, reviewrun.Settings, reviewrun.Block, func(reviewrun.Limits)) error {
			return func(_ context.Context, _ reviewrun.Settings, _ reviewrun.Block, limits func(reviewrun.Limits)) error {
				if len(s.started) == 1 {
					limits(reviewrun.Limits{Used: used, ResetsAt: s.now().Add(resets)})
				}
				return nil
			}
		}

		It("at the permission's threshold holds the next block until the window resets (R29)", func() {
			s.runner.PilotOnly = true
			s.work = report(0.7, 2*time.Hour)
			Expect(s.runner.Start(context.Background())).To(Succeed())
			Expect(s.started).To(HaveLen(2))
			total := time.Duration(0)
			for _, d := range s.slept {
				total += d
			}
			Expect(total).To(BeNumerically("~", 2*time.Hour, 5*time.Minute))
		})

		It("below the threshold holds nothing (R29)", func() {
			s.runner.PilotOnly = true
			s.work = report(0.69, 2*time.Hour)
			Expect(s.runner.Start(context.Background())).To(Succeed())
			Expect(s.slept).To(BeEmpty())
		})

		It("that resets only after the permission expires ends the run, and says so (R29)", func() {
			s.runner.PilotOnly = true
			s.work = report(0.9, 72*time.Hour)
			Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("plan's usage")))
			Expect(s.started).To(HaveLen(1))
			Expect(s.published("status.json")).To(ContainSubstring("stopped"))
		})
	})

	Describe("the permission's caps", func() {
		It("on trials stop before the block that would pass them (R24)", func() {
			s.runner.PilotOnly = true
			s.runner.Permission.Caps.Trials = 5 // one block with none and blind has three agent processes
			Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("trials")))
			Expect(s.started).To(HaveLen(1))
		})

		It("on run hours stop the next block (R24)", func() {
			s.runner.PilotOnly = true
			s.runner.Permission.Caps.RunHours = 0.0005
			Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("hours")))
			Expect(s.started).To(HaveLen(1))
		})

		It("still count after a crash (R24)", func() {
			s.runner.Permission.Caps.Trials = 6
			s.runner.PilotOnly = true
			Expect(s.runner.Start(context.Background())).To(Succeed())
			s.runner.PilotOnly = false
			s.freezeOnce(nil)
			Expect(s.runner.Start(context.Background())).NotTo(Succeed())
			Expect(s.confirmatory()).To(BeEmpty())
		})

		It("reach each agent process (R24)", func() {
			s.runner.PilotOnly = true
			s.work = func(_ context.Context, settings reviewrun.Settings, _ reviewrun.Block, _ func(reviewrun.Limits)) error {
				Expect(settings.Caps).To(Equal(reviewrun.Caps{Tokens: 5000000, Turns: 50, Timeout: 20 * time.Minute}))
				return nil
			}
			Expect(s.runner.Start(context.Background())).To(Succeed())
		})
	})

	It("ends at once when Anthropic refuses the login (R24)", func() {
		calls := 0
		s.runner.RunBlock = func(context.Context, reviewrun.Settings, reviewrun.Block, func(reviewrun.Limits), reviewhost.Keep) error {
			calls++
			return &reviewrun.Broken{Step: "author", Reason: "harness_error", Cause: reviewrun.ErrLogin}
		}
		Expect(s.runner.Start(context.Background())).To(MatchError(reviewrun.ErrLogin))
		Expect(calls).To(Equal(1))
		Expect(s.published("status.json")).To(ContainSubstring("login_refused"))
	})

	It("does not start without the private word list (R17)", func() {
		Expect(os.Remove(filepath.Join(s.home, "private-terms.txt"))).To(Succeed())
		Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("private-terms.txt")))
		Expect(s.started).To(BeEmpty())
	})
})

var _ = Describe("Publishing", func() {
	var s *study

	BeforeEach(func() {
		s = newStudy()
		s.runner.PilotOnly = true
	})

	It("pushes to the results branch only, and only files of the records directory (R17)", func() {
		main := s.results.git("rev-parse", "main")
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.results.git("rev-parse", "main")).To(Equal(main))
		Expect(s.results.git("for-each-ref", "--format=%(refname:short)", "refs/heads")).To(Equal("main\nreview-study-results"))
		for _, name := range s.publishedFiles() {
			Expect(name).To(HavePrefix("eval/review-study/records/"))
		}
	})

	It("adds to what the branch has, and never replaces its history (R17)", func() {
		s.results.git("checkout", "--quiet", "-b", "review-study-results")
		earlier := s.results.commit("earlier", map[string]string{"eval/review-study/records/old.json": "{}"})
		s.results.git("checkout", "--quiet", "main")
		Expect(s.runner.Start(context.Background())).To(Succeed())
		s.results.git("merge-base", "--is-ancestor", earlier, "review-study-results")
		Expect(s.published("old.json")).To(Equal("{}"))
	})

	It("holds a record with private data back, and counts it by step (R17)", func() {
		block := s.runner.RunBlock
		s.runner.RunBlock = func(ctx context.Context, settings reviewrun.Settings, b reviewrun.Block, limits func(reviewrun.Limits), keep reviewhost.Keep) error {
			return block(ctx, settings, b, limits, func(record reviewhost.Record) error {
				if b.Task.ID == "go-p1" {
					record.Trees[0].Diff = "the Invented-Codename project and " + secret
				}
				return keep(record)
			})
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.listing("pilot").HeldBack).To(Equal(map[string]int{"author": 1}))
		everything := s.results.git("grep", "--ignore-case", "--count", "held_back", "review-study-results")
		Expect(everything).To(ContainSubstring("go-p1.author"))
		for _, name := range s.publishedFiles() {
			content := strings.ToLower(s.results.git("show", "review-study-results:"+name))
			Expect(content).NotTo(ContainSubstring("invented-codename"))
			Expect(content).NotTo(ContainSubstring(secret))
		}
	})

	It("that fails does not stop the run, and is tried again (R29)", func() {
		s.runner.Remotes.Results = filepath.Join(s.home, "nowhere")
		Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("push")))
		Expect(s.started).To(HaveLen(2))
		s.runner.Remotes.Results = s.results.dir
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.started).To(HaveLen(2))
		Expect(s.listing("pilot").Files).To(HaveLen(2))
	})

	It("says that it waits, for people who cannot see this computer (R29)", func() {
		s.runner.PilotOnly = false
		ctx, stop := context.WithCancel(context.Background())
		s.onSleep = func(int) { stop() }
		Expect(s.runner.Start(ctx)).NotTo(Succeed())
		Expect(s.published("status.json")).To(ContainSubstring("waiting"))
		Expect(s.said).To(gbytes.Say("(?i)waiting"))
	})
})

var _ = Describe("An outage in the night", func() {
	var s *study

	BeforeEach(func() {
		s = newStudy()
		s.runner.Permission.Caps.RunHours = 24
	})

	outage := func(length time.Duration, cause error) {
		until := s.clock.Add(length)
		s.work = func(context.Context, reviewrun.Settings, reviewrun.Block, func(reviewrun.Limits)) error {
			if s.now().Before(until) {
				return &reviewrun.Broken{Step: "author", Reason: "harness_error", Cause: cause}
			}
			return nil
		}
	}

	It("of an hour and a quarter in the pilot is waited out (R29)", func() {
		s.runner.PilotOnly = true
		outage(75*time.Minute, reviewrun.ErrAPI)
		Expect(s.runner.Start(context.Background())).To(Succeed())
		for _, block := range s.listing("pilot").Blocks {
			Expect(block.Status).To(Equal("finished"))
		}
	})

	It("of three hours in the confirmatory runs costs no block (R29)", func() {
		s.onSleep = func(n int) {
			if n == 1 {
				s.freeze(nil)
				outage(3*time.Hour, reviewrun.ErrAPI)
			}
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		blocks := s.listing("confirmatory").Blocks
		Expect(blocks).To(HaveLen(6))
		for _, block := range blocks {
			Expect(block.Status).To(Equal("finished"), block.BlockID)
		}
	})

	It("in which the login is refused is waited out, once the login has worked (R29)", func() {
		s.onSleep = func(n int) {
			if n == 1 {
				s.freeze(nil)
				outage(time.Hour, reviewrun.ErrLogin)
			}
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		for _, block := range s.listing("confirmatory").Blocks {
			Expect(block.Status).To(Equal("finished"), block.BlockID)
		}
	})

	It("does not keep a block that finished meanwhile from being pushed (R29)", func() {
		s.draft["parallel_runs"] = 2
		s.runner.Draft, s.runner.PilotOnly = s.parse(), true
		ended, release := make(chan struct{}), make(chan struct{})
		s.runner.Tasks = append(s.runner.Tasks, s.runner.Tasks[0])
		extra := &s.runner.Tasks[len(s.runner.Tasks)-1]
		extra.ID, extra.Phase = "go-p2", "pilot"
		var first sync.Once
		s.work = func(_ context.Context, _ reviewrun.Settings, _ reviewrun.Block, limits func(reviewrun.Limits)) error {
			fast := false
			first.Do(func() { fast = true })
			if fast {
				limits(reviewrun.Limits{Used: 0.9, ResetsAt: s.now().Add(3 * time.Hour)})
				return nil
			}
			<-release
			return nil
		}
		s.onSleep = func(n int) {
			if n > 1 {
				return
			}
			close(release)
			Eventually(func() string { return s.published("pilot-blocks.json") }).WithTimeout(10 * time.Second).
				Should(MatchRegexp(`(?s)"finished".*"finished"`))
			close(ended)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(ended).To(BeClosed())
	})

	It("is not what three bad tasks look like: the good ones do not wait for them (R29)", func() {
		s.freezeOnce(nil)
		var finished time.Time
		s.work = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits)) error {
			if settings.Phase == "confirmatory" && block.Task.Language == "go" {
				return broken("harness_error")
			}
			finished = s.now()
			return nil
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(finished.Sub(noon.Add(-6 * time.Hour))).To(BeNumerically("<", 30*time.Minute))
		for _, block := range s.listing("confirmatory").Blocks {
			Expect(block.Status).To(Equal(map[bool]string{true: "failed", false: "finished"}[strings.HasPrefix(block.BlockID, "go")]))
		}
		Expect(s.clock).To(BeTemporally("<", noon), "the labels do not wait for hours either")
	})

	It("in which the login is refused is waited out from the first answer on, before any block finished (R29)", func() {
		s.runner.PilotOnly = true
		refused := 0
		s.work = func(context.Context, reviewrun.Settings, reviewrun.Block, func(reviewrun.Limits)) error {
			if refused++; refused <= 2 {
				return &reviewrun.Broken{Step: "blind", Reason: "harness_error", Cause: reviewrun.ErrLogin}
			}
			return nil
		}
		Expect(s.runner.Start(context.Background())).To(Succeed(), "the author session's record shows that the login works")
	})

	It("does not hold the runner beyond the last start (R29)", func() {
		s.onSleep = func(n int) {
			if n == 1 {
				s.freeze(nil)
				s.clock = noon.Add(5*time.Hour + 40*time.Minute)
				outage(3*time.Hour, reviewrun.ErrAPI)
			}
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.published("status.json")).To(ContainSubstring("last_start"))
		Expect(s.clock).To(BeTemporally("<", noon.Add(8*time.Hour)), "the labelling has an end too")
	})

	It("that killed the runner leaves tries without an outcome, which count, and the blocks go on (R29)", func() {
		s.runner.PilotOnly = true
		Expect(s.runner.Start(context.Background())).To(Succeed())
		path := filepath.Join(s.home, "state", "state.json")
		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		var state map[string]any
		Expect(json.Unmarshal(data, &state)).To(Succeed())
		try := state["blocks"].(map[string]any)["pilot"].(map[string]any)["go-p1"].([]any)[0].(map[string]any)
		try["outcome"], try["ended_at"] = "", nil
		Expect(os.WriteFile(path, s.encode(state), 0o600)).To(Succeed())
		s.started = nil
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.started).To(Equal([]string{"pilot/go-p1.2"}))
	})

	It("or an owner who stops and starts the runner uses up no try of a block (R29)", func() {
		s.runner.PilotOnly = true
		for range 8 {
			ctx, stop := context.WithCancel(context.Background())
			s.work = func(ctx context.Context, _ reviewrun.Settings, _ reviewrun.Block, _ func(reviewrun.Limits)) error {
				stop()
				return &reviewrun.Broken{Step: "author", Reason: "harness_error", Cause: ctx.Err()}
			}
			Expect(s.runner.Start(ctx)).NotTo(Succeed())
		}
		s.work = nil
		Expect(s.runner.Start(context.Background())).To(Succeed())
		for _, block := range s.listing("pilot").Blocks {
			Expect(block.Status).To(Equal("finished"))
		}
	})

	It("that leaves Git's lock behind does not end the pushes (R29)", func() {
		s.runner.PilotOnly = true
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(os.WriteFile(filepath.Join(s.home, "results-coach-vs-blind-review", ".git", "index.lock"), nil, 0o600)).To(Succeed())
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.slept).To(BeEmpty(), "the first push has to work")
	})

	It("in which the network goes silent ends a Git call soon after its time (R29)", func() {
		silent, err := net.Listen("tcp", "127.0.0.1:0")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(silent.Close)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		started := time.Now()
		Expect(reviewhost.FetchStudy(ctx, reviewhost.Home(s.home), reviewhost.Remotes{Study: "http://" + silent.Addr().String() + "/x.git"}, reviewhost.FirstStudy)).NotTo(Succeed())
		Expect(time.Since(started)).To(BeNumerically("<", 10*time.Second))
	})

	DescribeTable("is seen in Anthropic's answer (R29)", func(status int, online bool) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		DeferCleanup(server.Close)
		Expect(reviewhost.Answers(context.Background(), server.URL)).To(Equal(online))
	},
		Entry("a page that is not there is an answer", 404, true), Entry("an overloaded server is not", 529, false), Entry("nor a broken one", 500, false),
	)
})

var _ = Describe("The owner's totals", func() {
	It("are not passed by blocks that are still running, or died with their count (R24)", func() {
		s := newStudy()
		s.runner.PilotOnly = true
		perBlock := 3 * s.runner.Permission.Caps.TokensPerRun
		s.runner.Permission.Caps.TokensTotal = 2*perBlock - 1
		s.runner.RunBlock = func(context.Context, reviewrun.Settings, reviewrun.Block, func(reviewrun.Limits), reviewhost.Keep) error {
			state, err := os.ReadFile(filepath.Join(s.home, "state", "state.json"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(state)).To(ContainSubstring(fmt.Sprintf(`"tokens": %d`, perBlock)), "what a crash now would leave")
			return nil
		}
		Expect(s.runner.Start(context.Background())).To(Succeed(), "both blocks fit when the first one used less")
	})

	It("stop a block that might pass them (R24)", func() {
		s := newStudy()
		s.runner.PilotOnly = true
		s.runner.Permission.Caps.TokensTotal = 3*s.runner.Permission.Caps.TokensPerRun + 100
		Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("tokens")))
		Expect(s.started).To(HaveLen(1))
	})

	It("wait for a running block that will give tokens back, and do not end the phase (R24)", func() {
		s := newStudy()
		s.draft["parallel_runs"] = 2
		s.runner.Draft, s.runner.PilotOnly = s.parse(), true
		s.runner.Permission.Caps.TokensTotal = 4 * s.runner.Permission.Caps.TokensPerRun
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.started).To(HaveLen(2))
		Expect(s.most).To(Equal(1))
	})

	DescribeTable("count a process that was cut off with the tokens that were seen, and one call more up to its cap (R24)", func(seen, counted int64) {
		s := newStudy()
		s.runner.PilotOnly = true
		s.runner.Permission.Caps.TokensPerRun = 1_000_000
		s.runner.RunBlock = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits), keep reviewhost.Keep) error {
			record := authorRecord(settings, block, s.now())
			none := reviewrecords.Known[int64](0)
			process := &record.Processes[0]
			process.Usage = nil
			process.Calls = []reviewrecords.Call{{At: process.StartedAt, Model: "claude-opus-5-6", Agent: "main", Tokens: reviewrecords.Tokens{
				UncachedInput: none, CacheWrite: none, CacheWrite1h: none, CacheRead: reviewrecords.Known(seen), Output: none,
			}}}
			return keep(record)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		state, err := os.ReadFile(filepath.Join(s.home, "state", "state.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(state)).To(ContainSubstring(fmt.Sprintf(`"tokens": %d`, counted)))
	},
		Entry("early", int64(100_000), int64(350_000)),
		Entry("just before its cap", int64(900_000), int64(1_000_000)),
		Entry("by the call that passed its cap", int64(1_100_000), int64(1_100_000)),
	)

	It("keep the used hours of blocks that overlap, for a runner that dies between them (R24)", func() {
		s := newStudy()
		s.draft["parallel_runs"] = 2
		s.runner.Draft, s.runner.PilotOnly = s.parse(), true
		first, second := make(chan struct{}), make(chan struct{})
		var saved struct {
			ActiveSeconds float64 `json:"active_seconds"`
		}
		s.runner.RunBlock = func(_ context.Context, _ reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits), _ reviewhost.Keep) error {
			if block.Task.ID == "go-p1" {
				<-second
				Expect(s.sleep(context.Background(), time.Hour)).To(Succeed())
				close(first)
				return nil
			}
			close(second)
			<-first
			Eventually(func() float64 {
				data, err := os.ReadFile(filepath.Join(s.home, "state", "state.json"))
				Expect(err).NotTo(HaveOccurred())
				Expect(json.Unmarshal(data, &saved)).To(Succeed())
				return saved.ActiveSeconds
			}).Should(BeNumerically(">=", 3600), "what a crash now would leave")
			return nil
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
	})

	It("still count what an earlier run used that --fresh put aside (R24)", func() {
		s := newStudy()
		s.runner.PilotOnly = true
		s.runner.Permission.Caps.Trials = 6
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(s.home, "earlier", "1"), 0o700)).To(Succeed())
		Expect(os.Rename(filepath.Join(s.home, "state"), filepath.Join(s.home, "earlier", "1", "state"))).To(Succeed())
		Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("trials")))
		Expect(s.started).To(HaveLen(2))
	})
})

var _ = Describe("A new run after an earlier one", func() {
	It("leaves none of the earlier run's files on the results branch's newest commit (R29)", func() {
		s := newStudy()
		s.freezeOnce(nil)
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.publishedFiles()).To(ContainElement(ContainSubstring("/confirmatory/")))
		for _, name := range []string{"state", "records"} {
			Expect(os.RemoveAll(filepath.Join(s.home, name))).To(Succeed())
		}
		s.runner.PilotOnly = true
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.publishedFiles()).NotTo(ContainElement(MatchRegexp("confirmatory|labelling")))
	})
})
