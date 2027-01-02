package reviewhost_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/modelstudy"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("The second study's trial on the real containers, with a stand-in for the models", func() {
	It("gives records that can be graded, measured and decided on, from the code before the hook only (R71)", func(ctx SpecContext) {
		if _, err := (reviewsandbox.Docker{}).Server(ctx); err != nil {
			if os.Getenv(requireDocker) != "" {
				Fail("Docker does not answer: " + err.Error())
			}
			Skip("Docker does not answer. Set " + requireDocker + "=1 to make this a failure")
		}
		root := filepath.Join("..", "..", "..", "..")
		s := newStudy()
		s.showWhy()
		s.useModelPlan(root)
		cache, err := os.UserCacheDir()
		Expect(err).NotTo(HaveOccurred())
		prompts, err := reviewrun.LoadPrompts(filepath.Join(root, reviewhost.ModelStudy.Prompts))
		Expect(err).NotTo(HaveOccurred())
		Expect(s.runner.RealContainers(ctx, reviewsandbox.Recipe{
			HookScript: filepath.Join("..", "..", "evalgen", "coach-self-review.sh"), Cache: filepath.Join(cache, "coach-review-study-tests"),
		}, prompts, reviewsandbox.StandIn{PlanUsed: "0.10"})).To(Succeed())
		s.runner.Now, s.runner.PilotOnly = time.Now, true

		Expect(s.runner.Start(ctx)).To(Succeed(), string(s.said.Contents()))

		dir := GinkgoT().TempDir()
		records, plan, sessions, decision := filepath.Join(dir, "records"), filepath.Join(dir, "plan.json"), filepath.Join(dir, "sessions.json"), filepath.Join(dir, "decision.json")
		Expect(os.Mkdir(records, 0o755)).To(Succeed())
		Expect(os.WriteFile(plan, s.encode(s.draft), 0o600)).To(Succeed())
		for _, file := range s.publishedFiles() {
			if name, is := strings.CutPrefix(file, "eval/review-study/records/pilot/"); is {
				if strings.Contains(name, ".author_with_hook.") {
					var record reviewrecords.Record
					Expect(json.Unmarshal([]byte(s.published("pilot/"+name)), &record)).To(Succeed())
					run := record.Processes[0].CoachRuns[0]
					GinkgoWriter.Println(name, run.Output)
					Expect(run.ExitCode).To(BeElementOf(reviewrecords.Known[int64](0), reviewrecords.Known[int64](2)), "the pinned Coach works with this version of the hook")
				}
				Expect(os.WriteFile(filepath.Join(records, name), []byte(s.published("pilot/"+name)), 0o600)).To(Succeed())
			}
		}
		tasks := filepath.Join(root, "eval", "fixtures", "review")
		var stdout, stderr bytes.Buffer
		Expect(reviewgrade.GradeCommand([]string{"--tasks", tasks, "--protocol", plan, "--eval-module", filepath.Join(root, "eval"), "--records", records, "--held", filepath.Join(dir, "held"), "--before-hook-only"}, &stdout, &stderr)).To(Equal(0), stderr.String())
		Expect(modelstudy.MeasureCommand([]string{"--plan", plan, "--tasks", tasks, "--records", records, "--quality-tools", filepath.Join(root, "eval", "model-study", "quality"), "--out", sessions, "--before-hook-only"}, &stdout, &stderr)).To(Equal(0), stderr.String())
		Expect(modelstudy.DecideCommand([]string{"--plan", plan, "--sessions", sessions, "--out", decision}, &stdout, &stderr)).To(Equal(0), stderr.String())

		data, err := os.ReadFile(sessions)
		Expect(err).NotTo(HaveOccurred())
		var measured modelstudy.Measurements
		Expect(json.Unmarshal(data, &measured)).To(Succeed())
		Expect(measured.LeftOut).To(BeEmpty())
		Expect(measured.Sessions).To(HaveLen(8), "two tasks in four cells")
		for _, session := range measured.Sessions {
			Expect(session.Before.Unmeasured).To(BeEmpty(), session.Record)
			Expect(session.Before.Dollars).NotTo(BeNil())
			Expect(session.Before.NothingBroken).NotTo(BeNil())
			Expect(session.Before.Problems).NotTo(BeEmpty())
			Expect(session.End).To(Equal(modelstudy.State{}))
		}
	}, NodeTimeout(10*time.Minute))
})

// useModelPlan gives the study the second study's committed plan, with two tasks for the trial, in all four cells.
func (s *study) useModelPlan(root string) {
	GinkgoHelper()
	data, err := os.ReadFile(filepath.Join(root, reviewhost.ModelStudy.Draft))
	Expect(err).NotTo(HaveOccurred())
	s.draft = nil
	Expect(json.Unmarshal(data, &s.draft)).To(Succeed())
	trial := s.draft["trial"].(map[string]any)
	trial["tasks"], trial["cells"], trial["fewest_tasks"] = []any{"go-01", "ts-03"}, []any{"sonnet_rules", "sonnet_no-rules", "opus_rules", "opus_no-rules"}, 2
	now := time.Now().UTC()
	s.draft["clock"] = map[string]any{"last_start": now.Add(time.Hour).Format(time.RFC3339), "stop_open_runs": now.Add(2 * time.Hour).Format(time.RFC3339)}
	s.runner.Draft = s.parse()
	s.runner.Tasks, err = reviewtasks.LoadAll(filepath.Join(root, "eval", "fixtures", "review"))
	Expect(err).NotTo(HaveOccurred())
	s.runner.TaskTrees, s.runner.TreesWithoutRules = s.runner.Draft.Seeds.TasksSHA256, s.runner.Draft.Seeds.TasksWithoutRulesSHA256
	s.runner.KeysSHA256 = s.runner.Draft.Seeds.KeysSHA256
	permission := reviewhost.Permission{}
	Expect(json.Unmarshal([]byte(permissionRecord(twoModels)), &permission)).To(Succeed())
	permission.Caps.TokensPerRun, permission.Caps.TimeoutSeconds = 5_000_000, 1200
	permission.Expires = now.Add(48 * time.Hour).Format(time.DateOnly)
	s.runner.Permission = permission
}
