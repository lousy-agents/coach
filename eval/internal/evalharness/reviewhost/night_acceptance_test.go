package reviewhost_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// requireDocker makes a computer without Docker fail this spec, where it would otherwise be skipped.
const requireDocker = "REVIEW_SANDBOX_REQUIRE_DOCKER"

var _ = Describe("A whole study on the real containers, with a stand-in for the model", func() {
	It("goes from the pilot to the labels without a person, and publishes records that can be read again (R15, R33)", func(ctx SpecContext) {
		if _, err := (reviewsandbox.Docker{}).Server(ctx); err != nil {
			if os.Getenv(requireDocker) != "" {
				Fail("Docker does not answer: " + err.Error())
			}
			Skip("Docker does not answer. Set " + requireDocker + "=1 to make this a failure")
		}
		s := newStudy()
		s.useSamples(ctx)
		cache, err := os.UserCacheDir()
		Expect(err).NotTo(HaveOccurred())
		prompts, err := reviewrun.LoadPrompts(filepath.Join("..", "..", "..", "..", "docs", "evaluation", "review-study", "prompts"))
		Expect(err).NotTo(HaveOccurred())
		Expect(s.runner.RealContainers(ctx, reviewsandbox.Recipe{
			HookScript: filepath.Join("..", "..", "evalgen", "coach-self-review.sh"), Cache: filepath.Join(cache, "coach-review-study-tests"),
		}, prompts, reviewsandbox.StandIn{PlanUsed: "0.10"})).To(Succeed())
		s.runner.Now = time.Now
		s.freezeOnce(nil)

		Expect(s.runner.Start(ctx)).To(Succeed(), string(s.said.Contents()))

		files := s.publishedFiles()
		arms, labels := map[string]int{}, 0
		for _, file := range files {
			name := strings.TrimPrefix(file, "eval/review-study/records/")
			switch {
			case strings.HasPrefix(name, "confirmatory/"):
				var record reviewrecords.Record
				Expect(json.Unmarshal([]byte(s.published(name)), &record)).To(Succeed())
				Expect(record.Exit.Reason).To(Equal("completed"), name)
				arms[record.Step]++
			case strings.HasPrefix(name, "labelling/"):
				labels++
			}
		}
		Expect(arms).To(HaveLen(6), "every step of every arm")
		Expect(arms).To(HaveEach(2), "one task in each language")
		Expect(labels).To(BeNumerically(">=", 2), "two labellers")
	}, NodeTimeout(10*time.Minute))
})

// useSamples gives the study the sample tasks, once as pilot tasks and once as the others.
func (s *study) useSamples(ctx context.Context) {
	GinkgoHelper()
	var tasks []reviewtasks.Task
	trees := map[string]map[string]string{"go": {}, "typescript": {}}
	for _, sample := range []string{"go-sample", "ts-sample"} {
		for phase, suffix := range map[string]string{"pilot": "-pilot", "confirmatory": "-main"} {
			dir := filepath.Join(GinkgoT().TempDir(), sample+suffix)
			Expect(os.CopyFS(dir, os.DirFS(filepath.Join("..", "reviewtasks", "testdata", sample)))).To(Succeed())
			manifest := filepath.Join(dir, "task.json")
			data, err := os.ReadFile(manifest)
			Expect(err).NotTo(HaveOccurred())
			text := strings.Replace(string(data), `"id": "`+sample+`"`, `"id": "`+sample+suffix+`"`, 1)
			text = strings.Replace(text, `"phase": "pilot"`, `"phase": "`+phase+`"`, 1)
			Expect(os.WriteFile(manifest, []byte(text), 0o600)).To(Succeed())
			task, err := reviewtasks.Load(dir)
			Expect(err).NotTo(HaveOccurred())
			tasks = append(tasks, task)
			if phase == "confirmatory" {
				trees[task.Language][task.ID], err = reviewrun.StartTree(ctx, task)
				Expect(err).NotTo(HaveOccurred())
			}
		}
	}
	one := map[string]any{"synthetic": map[string]any{"tasks": 1, "with_problems": 1}}
	s.draft["sample"] = map[string]any{"tasks_per_language": 1, "sources": map[string]any{"go": one, "typescript": one}}
	s.draft["seeds"].(map[string]any)["tasks_sha256"] = trees
	s.draft["arms"] = []any{"none", "blind", "coach_hook", "coach_tool"}
	s.draft["pins"] = map[string]any{"generator_version": "1"}
	s.draft["publication"] = map[string]any{"marker_string": "invented-marker-4711"}
	now := time.Now().UTC()
	s.draft["clock"] = map[string]any{"last_start": now.Add(time.Hour).Format(time.RFC3339), "stop_open_runs": now.Add(2 * time.Hour).Format(time.RFC3339)}
	s.runner.Tasks, s.runner.TaskTrees, s.runner.Draft = tasks, trees, s.parse()
	s.runner.Permission.Expires = now.Add(48 * time.Hour).Format(time.DateOnly)
}
