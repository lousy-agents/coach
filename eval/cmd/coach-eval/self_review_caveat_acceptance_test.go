package main_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// selfReviewCaveat is the sentence the agent reads before it acts on a finding (#950): Coach has not measured how often
// its findings are right, so a match is a pattern to check, not a confirmed defect.
const selfReviewCaveat = "Coach has not measured how often these findings are correct; each is a syntactic pattern match. " +
	"Verify the problem is real before changing code; 'not applicable, because …' is a complete answer."

// introducedFindingReport is a worktree report with one new finding, shaped as the hook reads it.
const introducedFindingReport = `{"scope":{"policy":null,"worktree":{"modified":1,"added":0,"deleted":0,"untracked":0}},` +
	`"summary":{"files_analyzed":1,"introduced_signals":1},` +
	`"coverage":{"files_analyzed":1,"excluded":[]},` +
	`"signals":[{"lifecycle":"introduced","rule_id":"security.toctou_check_then_act","severity":"medium",` +
	`"path":"cmd/store.go","location":{"start_row":4,"end_byte":10},` +
	`"evidence":"missing-file check then create","recommendation":"create with O_EXCL"}],` +
	`"diagnostics":[]}`

type blockDecision struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

var _ = Describe("the self-review hook tells the agent that findings are unmeasured pattern matches (#950)", func() {
	modes := map[string]bool{"with jq": true, "without jq": false}

	for scriptName, scriptPath := range selfReviewCopies {
		for modeName, withJQ := range modes {
			Describe(scriptName+", "+modeName, func() {
				When("the review reports new findings (AC-1)", func() {
					It("carries the caveat in the exit 2 reason on stderr", func() {
						run := runSelfReview(scriptPath(), introducedFindingReport, 0, withJQ)

						Expect(run.exitCode).To(Equal(2), "stderr: %s", run.stderr)
						Expect(run.stderr).To(ContainSubstring(selfReviewCaveat))
					})

					It("carries the caveat in the json block reason", func() {
						run := runSelfReview(scriptPath(), introducedFindingReport, 0, withJQ, "json")

						Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
						var decision blockDecision
						Expect(json.Unmarshal([]byte(run.stdout), &decision)).To(Succeed(), "stdout: %s", run.stdout)
						Expect(decision.Decision).To(Equal("block"))
						Expect(decision.Reason).To(ContainSubstring(selfReviewCaveat))
					})
				})

				When("the review reports no findings (AC-2)", func() {
					clean := hookReport{modified: 1, filesAnalyzed: 1}.json()

					It("stays silent in exit 2 mode, as today", func() {
						run := runSelfReview(scriptPath(), clean, 0, withJQ)

						Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
						Expect(run.stderr).To(BeEmpty())
						Expect(run.stdout).To(BeEmpty())
					})

					It("stays silent in json mode, as today", func() {
						run := runSelfReview(scriptPath(), clean, 0, withJQ, "json")

						Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
						Expect(run.stderr).To(BeEmpty())
						Expect(run.stdout).To(BeEmpty())
					})
				})
			})
		}
	}
})
