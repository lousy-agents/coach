package reviewhost_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("The labelling after the last confirmatory run", func() {
	var s *study

	BeforeEach(func() {
		s = newStudy()
		s.freezeOnce(nil)
	})

	type answer struct {
		Labeller int    `json:"labeller"`
		Batch    int    `json:"batch"`
		Answer   string `json:"answer"`
		Items    string `json:"items_sha256"`
	}

	It("gives every batch to two new agents and pushes their answers as they are (R43)", func() {
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.labels).To(HaveLen(6), "three batches, two agents each")
		seen := map[string]int{}
		for _, prompt := range s.labels {
			Expect(prompt).To(HavePrefix("LABEL\n"))
			Expect(strings.Count(prompt, "\n\n")).To(Equal(1), "two findings, a blank line apart")
			seen[prompt]++
		}
		Expect(seen).To(HaveLen(3))
		Expect(seen).To(HaveEach(2))
		for labeller := 1; labeller <= 2; labeller++ {
			for batch := 1; batch <= 3; batch++ {
				var read answer
				Expect(json.Unmarshal([]byte(s.published(fmt.Sprintf("labelling/%d.%d.json", labeller, batch))), &read)).To(Succeed())
				Expect(read.Labeller).To(Equal(labeller))
				Expect(read.Batch).To(Equal(batch))
				Expect(read.Answer).To(Equal(`{"finding": "f01", "problem": null}`))
				Expect(read.Items).To(HaveLen(64))
			}
		}
		Expect(s.published("labelling/sample.json")).To(ContainSubstring(`"seed"`))
		Expect(s.published("status.json")).To(ContainSubstring(`"done"`))
	})

	It("begins only after the raw records and their hash are pushed (R43)", func() {
		label := s.runner.Label
		s.runner.Label = func(ctx context.Context, settings reviewrun.Settings, prompt string, limits func(reviewrun.Limits)) (reviewrun.Answer, error) {
			Expect(s.published("confirmatory/go-01.author.1.1.json")).NotTo(BeEmpty())
			Expect(s.listing("confirmatory").RecordsSHA256).To(HaveLen(64))
			Expect(s.published("status.json")).To(ContainSubstring("labelling"))
			return label(ctx, settings, prompt, limits)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.labels).NotTo(BeEmpty())
	})

	It("draws only from the finished try of each block (R43)", func() {
		var drawn []string
		s.work = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits)) error {
			if settings.Phase == "confirmatory" && (block.Attempt == 1 || block.Task.ID == "go-02") {
				return broken("harness_error")
			}
			return nil
		}
		s.runner.Draw = func(ctx context.Context, records []reviewrecords.Record, tasks []reviewtasks.Task, seed string) (reviewhost.Sample, error) {
			for _, record := range records {
				drawn = append(drawn, fmt.Sprintf("%s.%d", record.Task.ID, record.Attempt))
			}
			return s.draw(ctx, records, tasks, seed)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(drawn).To(ConsistOf("go-01.2", "go-03.2", "ts-01.2", "ts-02.2", "ts-03.2"))
	})

	DescribeTable("that fails leaves the pushed records as they are, and the study still ends (R43)", func(spoil func()) {
		spoil()
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(len(s.listing("confirmatory").Files)).To(BeNumerically(">=", 6))
		Expect(s.published("confirmatory/go-01.author.1.1.json")).NotTo(BeEmpty())
		Expect(s.published("status.json")).To(And(ContainSubstring(`"done"`), ContainSubstring("labels_incomplete")))
	},
		Entry("an agent that cannot run", func() {
			s.runner.Label = func(context.Context, reviewrun.Settings, string, func(reviewrun.Limits)) (reviewrun.Answer, error) {
				return reviewrun.Answer{}, broken("harness_error")
			}
		}),
		Entry("a drawing that fails", func() {
			s.runner.Draw = func(context.Context, []reviewrecords.Record, []reviewtasks.Task, string) (reviewhost.Sample, error) {
				return reviewhost.Sample{}, errors.New("no findings")
			}
		}),
	)

	It("has ten trials and half an hour that no confirmatory block may take (R43)", func() {
		s.work = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits)) error {
			if settings.Phase == "confirmatory" && block.Attempt == 1 {
				return broken("harness_error")
			}
			return nil
		}
		s.runner.Permission.Caps.Trials = 6 + 18 + 10
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.labels).NotTo(BeEmpty())
		Expect(s.published("status.json")).To(And(ContainSubstring("trials_cap"), Not(ContainSubstring("labels_incomplete"))))
	})

	It("still has its half hour when the run hours end the confirmatory runs (R43)", func() {
		s.work = func(_ context.Context, settings reviewrun.Settings, _ reviewrun.Block, _ func(reviewrun.Limits)) error {
			if settings.Phase == "confirmatory" {
				s.clock = s.clock.Add(20 * time.Minute)
			}
			return nil
		}
		s.runner.Permission.Caps.RunHours = 1
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.confirmatory()).To(HaveLen(2))
		Expect(s.labels).NotTo(BeEmpty())
		Expect(s.published("status.json")).To(ContainSubstring("run_hours_cap"))
	})

	It("holds back an answer with private data (R17)", func() {
		label := s.runner.Label
		s.runner.Label = func(ctx context.Context, settings reviewrun.Settings, prompt string, limits func(reviewrun.Limits)) (reviewrun.Answer, error) {
			answer, err := label(ctx, settings, prompt, limits)
			answer.Text += "invented-codename"
			return answer, err
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.publishedFiles()).NotTo(ContainElement(HaveSuffix("labelling/1.1.json")))
		Expect(s.published("labelling/1.1.held.json")).To(ContainSubstring("private_term"))
	})

	It("counts the tokens of a call that failed (R24)", func() {
		label := s.runner.Label
		failed := false
		s.runner.Label = func(ctx context.Context, settings reviewrun.Settings, prompt string, limits func(reviewrun.Limits)) (reviewrun.Answer, error) {
			if !failed {
				failed = true
				return reviewrun.Answer{Tokens: 77}, broken("token_cap")
			}
			return label(ctx, settings, prompt, limits)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.published("labelling-blocks.json")).To(ContainSubstring(`"tokens": 77`))
	})

	It("counts an answer that was written just before a crash (R43)", func() {
		label := s.runner.Label
		s.runner.Label = func(ctx context.Context, settings reviewrun.Settings, prompt string, limits func(reviewrun.Limits)) (reviewrun.Answer, error) {
			if len(s.labels) == 0 {
				Expect(os.WriteFile(filepath.Join(s.home, "records", "labelling", "1.1.json"), []byte("{}"), 0o600)).To(Succeed())
			}
			return label(ctx, settings, prompt, limits)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.labels).To(HaveLen(6))
		Expect(s.published("status.json")).NotTo(ContainSubstring("labels_incomplete"))
	})

	It("after a crash goes on with the same drawing and the calls that are missing (R43)", func() {
		ctx, crash := context.WithCancel(context.Background())
		label := s.runner.Label
		s.runner.Label = func(c context.Context, settings reviewrun.Settings, prompt string, limits func(reviewrun.Limits)) (reviewrun.Answer, error) {
			if len(s.labels) == 2 {
				crash()
				return reviewrun.Answer{}, broken("harness_error")
			}
			return label(c, settings, prompt, limits)
		}
		Expect(s.runner.Start(ctx)).NotTo(Succeed())
		s.runner.Label = label
		s.runner.Draw = func(context.Context, []reviewrecords.Record, []reviewtasks.Task, string) (reviewhost.Sample, error) {
			Fail("it drew again")
			return reviewhost.Sample{}, nil
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.labels).To(HaveLen(6))
		Expect(s.confirmatory()).To(HaveLen(6))
	})
})
