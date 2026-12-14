package evalfreshclone_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalfreshclone"
)

type fakeCloner struct {
	fail map[string]error
	got  []string
}

func (c *fakeCloner) Clone(_ context.Context, repo evalfreshclone.Repo, dir string) error {
	c.got = append(c.got, repo.Name+"@"+repo.SHA)
	return c.fail[repo.Name]
}

type fakeRunner struct {
	results map[string]evalfreshclone.Result
	calls   []string
}

func (r *fakeRunner) Run(_ context.Context, dir string, args []string) evalfreshclone.Result {
	key := dir[strings.LastIndex(dir, "/")+1:] + " " + strings.Join(args, " ")
	r.calls = append(r.calls, key)
	for want, result := range r.results {
		if strings.Contains(key, want) {
			return result
		}
	}
	return evalfreshclone.Result{ExitCode: 1, Stderr: "unscripted: " + key}
}

const reportJSON = `{"schema_version":"1","scope":{"baseline":true},"summary":{"files_analyzed":3},"signals":[]}`

func readiness(status string, actions int) string {
	items := make([]string, actions)
	for i := range items {
		items[i] = `{"kind":"install_supported_runtime","executable":false}`
	}
	return fmt.Sprintf(`{"schema_version":"1","status":%q,"next_actions":[%s]}`, status, strings.Join(items, ","))
}

var _ = Describe("Classify", func() {
	DescribeTable("a coach run ends in exactly one outcome",
		func(check evalfreshclone.Check, result evalfreshclone.Result, want evalfreshclone.Outcome) {
			Expect(evalfreshclone.Classify(check, result).Outcome).To(Equal(want))
		},
		Entry("a baseline that exits 0 with a JSON report is a report",
			evalfreshclone.Baseline, evalfreshclone.Result{Stdout: reportJSON}, evalfreshclone.OutcomeReport),
		Entry("a baseline that exits 0 with no report is a failure",
			evalfreshclone.Baseline, evalfreshclone.Result{Stdout: "hello"}, evalfreshclone.OutcomeFailure),
		Entry("a baseline that exits non-zero with a report on stdout is a failure",
			evalfreshclone.Baseline, evalfreshclone.Result{ExitCode: 1, Stdout: reportJSON}, evalfreshclone.OutcomeFailure),
		Entry("a baseline that could not start is a failure",
			evalfreshclone.Baseline, evalfreshclone.Result{StartErr: errors.New("no such file")}, evalfreshclone.OutcomeFailure),
		Entry("a ready project check is a report",
			evalfreshclone.CheckProject, evalfreshclone.Result{Stdout: readiness("ready", 0)}, evalfreshclone.OutcomeReport),
		Entry("a project check naming one next action is one clear next action",
			evalfreshclone.CheckProject, evalfreshclone.Result{Stdout: readiness("needs_prerequisite", 1)}, evalfreshclone.OutcomeNextAction),
		Entry("a project check naming several next actions is a failure",
			evalfreshclone.CheckProject, evalfreshclone.Result{Stdout: readiness("needs_prerequisite", 6)}, evalfreshclone.OutcomeFailure),
		Entry("a project check that is not ready and names no next action is a failure",
			evalfreshclone.CheckProject, evalfreshclone.Result{Stdout: readiness("needs_prerequisite", 0)}, evalfreshclone.OutcomeFailure),
		Entry("a project check that exits non-zero is a failure even with one next action",
			evalfreshclone.CheckProject, evalfreshclone.Result{ExitCode: 2, Stdout: readiness("needs_prerequisite", 1)}, evalfreshclone.OutcomeFailure),
		Entry("a project check with unparseable output is a failure",
			evalfreshclone.CheckProject, evalfreshclone.Result{Stdout: "{"}, evalfreshclone.OutcomeFailure),
	)
})

var _ = Describe("Measure", func() {
	goRepo := evalfreshclone.Repo{Name: "gorepo", URL: "https://example.test/gorepo", SHA: "aaa", Language: evalfreshclone.Go}
	tsRepo := evalfreshclone.Repo{Name: "tsrepo", URL: "https://example.test/tsrepo", SHA: "bbb", Language: evalfreshclone.TypeScript}

	When("every run ends in a report or one clear next action", func() {
		It("runs a baseline in each repository and a project check in each TypeScript repository and prints the ratio", func() {
			cloner := &fakeCloner{}
			runner := &fakeRunner{results: map[string]evalfreshclone.Result{
				"gorepo codesignal --baseline":     {Stdout: reportJSON},
				"tsrepo codesignal --baseline --f": {Stdout: reportJSON},
				"--check-project":                  {Stdout: readiness("needs_prerequisite", 1)},
			}}

			report := evalfreshclone.Measure(context.Background(), cloner, runner, "/work", []evalfreshclone.Repo{goRepo, tsRepo})

			Expect(cloner.got).To(Equal([]string{"gorepo@aaa", "tsrepo@bbb"}))
			Expect(runner.calls).To(HaveLen(3))
			Expect(runner.calls[2]).To(And(ContainSubstring("--check-project"), ContainSubstring("--project-language typescript")))
			Expect(runner.calls[2]).NotTo(ContainSubstring("--no-interactive"), "coach rejects --check-project with --no-interactive")
			var out bytes.Buffer
			report.Write(&out)
			Expect(out.String()).To(ContainSubstring("ratio: 3/3"))
			Expect(out.String()).To(ContainSubstring("gorepo baseline report"))
			Expect(out.String()).To(ContainSubstring("tsrepo check-project one-clear-next-action"))
		})
	})

	When("a run ends in neither", func() {
		It("names it a failure with its captured output and counts it against the ratio", func() {
			cloner := &fakeCloner{}
			runner := &fakeRunner{results: map[string]evalfreshclone.Result{
				"gorepo": {ExitCode: 1, Stdout: "partial", Stderr: "boom: cannot read module"},
			}}

			report := evalfreshclone.Measure(context.Background(), cloner, runner, "/work", []evalfreshclone.Repo{goRepo})

			var out bytes.Buffer
			report.Write(&out)
			Expect(out.String()).To(ContainSubstring("gorepo baseline failure"))
			Expect(out.String()).To(ContainSubstring("boom: cannot read module"))
			Expect(out.String()).To(ContainSubstring("partial"))
			Expect(out.String()).To(ContainSubstring("ratio: 0/1"))
		})
	})

	When("a clone fails", func() {
		It("names that repository a failure with the clone error and runs no coach in it", func() {
			cloner := &fakeCloner{fail: map[string]error{"gorepo": errors.New("fetch: repository not found")}}
			runner := &fakeRunner{results: map[string]evalfreshclone.Result{"tsrepo": {Stdout: reportJSON}}}

			report := evalfreshclone.Measure(context.Background(), cloner, runner, "/work", []evalfreshclone.Repo{goRepo, tsRepo})

			var out bytes.Buffer
			report.Write(&out)
			Expect(out.String()).To(ContainSubstring("gorepo clone failure"))
			Expect(out.String()).To(ContainSubstring("fetch: repository not found"))
			Expect(runner.calls).NotTo(ContainElement(ContainSubstring("gorepo")))
		})
	})
})
