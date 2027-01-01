package validationtasks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	macRunnerScript   = ".github/scripts/check-mac-runner-missing.sh"
	macInstallJob     = "npm-install (darwin-arm64, macos-latest, portable)"
	macInstallJobID   = 7
	neverAcquired     = "The job was not acquired by Runner of type hosted even after multiple attempts"
	capacityNotice    = "Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times."
	macRunnerTestRun  = "42"
	macRunnerTestTry  = "3"
	macRunnerRepoName = "lousy-agents/coach"
)

// macRunnerGitHubCLI answers for one run and for the jobs and reasons it has files for, so a script that asks about
// anything else gets an error. The first two calls for $FAKE_GH_EARLY get the file early.json, or an error without it.
const macRunnerGitHubCLI = `#!/bin/sh
[ "$1" = api ] || exit 2
case "$2" in
"repos/lousy-agents/coach/actions/runs/42/attempts/"*"/jobs?per_page=100") file="jobs-${2#*/attempts/}"; file="${file%%/*}" ;;
"repos/lousy-agents/coach/check-runs/"*"/annotations?per_page=100") file="annotations-${2#*/check-runs/}"; file="${file%%/*}" ;;
*) echo "fake gh: HTTP 404 $2" >&2; exit 1 ;;
esac
echo asked >>"$FAKE_GH_DIR/asked-$file"
if [ "$file" = "$FAKE_GH_EARLY" ] && [ "$(wc -l <"$FAKE_GH_DIR/asked-$file")" -le 2 ]; then file=early; fi
cat "$FAKE_GH_DIR/$file.json"
`

const (
	currentJobs    = "jobs-3"
	currentReasons = "annotations-307"
)

type (
	macJob        map[string]any
	macAnnotation struct {
		Level   string `json:"annotation_level"`
		Message string `json:"message"`
	}
	macRunnerAnswer struct {
		attempts map[int][]macJob
		missing  int // jobs of the current attempt that GitHub counts and doesn't list
		reasons  map[int][]macAnnotation
		early    string // the answer that GitHub gives at first in place of this one, with early.json
		earlyIs  string
	}
	macRunnerVerdict struct {
		log, written, summary string
		err                   error
	}
)

func finishedJob(id int, name, conclusion string) macJob {
	return macJob{
		"id": id, "name": name, "conclusion": conclusion, "runner_id": 1000 + id,
		"steps": []map[string]any{{"name": "Set up job"}}, "completed_at": fmt.Sprintf("2026-12-30T0%d:00:00Z", id/100),
	}
}

func portableInstallJob(platform string) string { return "npm-install (" + platform + ", portable)" }

// attemptWithoutMac lists the jobs in GitHub's own order, with the Mac before the other platforms.
func attemptWithoutMac(attempt int) []macJob {
	id := func(job int) int { return 100*attempt + job }
	mac := finishedJob(id(macInstallJobID), macInstallJob, "cancelled")
	mac["runner_id"], mac["steps"] = 0, []map[string]any{}
	return []macJob{
		finishedJob(id(1), "verify", "success"),
		mac,
		finishedJob(id(2), portableInstallJob("win32-x64, windows-latest"), "success"),
		finishedJob(id(3), portableInstallJob("darwin-x64, macos-15-intel"), "success"),
		finishedJob(id(4), "npm-install-alpine", "success"),
	}
}

func noRunnerCame() []macAnnotation {
	return []macAnnotation{{"failure", neverAcquired}, {"notice", capacityNotice}}
}

// neverStarted is what GitHub reported for run 52663614054, whose Mac job got no runner in two attempts.
func neverStarted() *macRunnerAnswer {
	answer := &macRunnerAnswer{attempts: map[int][]macJob{}, reasons: map[int][]macAnnotation{}}
	for attempt := 1; attempt <= 3; attempt++ {
		answer.attempts[attempt] = attemptWithoutMac(attempt)
		answer.reasons[100*attempt+macInstallJobID] = noRunnerCame()
	}
	return answer
}

func (answer *macRunnerAnswer) mac(attempt int) macJob { return answer.attempts[attempt][1] }

func (answer *macRunnerAnswer) ranOnMac(attempt int, conclusion string) {
	id := 100*attempt + macInstallJobID
	answer.attempts[attempt][1] = finishedJob(id, macInstallJob, conclusion)
	answer.reasons[id] = nil
}

// carryOver is what GitHub does with a job that a re-run leaves alone: a copy under a new id, without the reason.
func (answer *macRunnerAnswer) carryOver(from, to int) {
	copied := macJob{}
	for key, value := range answer.mac(from) {
		copied[key] = value
	}
	copied["id"] = 100*to + macInstallJobID
	answer.attempts[to][1] = copied
	answer.reasons[100*to+macInstallJobID] = nil
}

func (answer *macRunnerAnswer) because(message string) {
	answer.reasons[300+macInstallJobID][0].Message = message
}

func jobList(jobs []macJob, missing int) string {
	GinkgoHelper()
	encoded, err := json.Marshal(map[string]any{"total_count": len(jobs) + missing, "jobs": jobs})
	Expect(err).NotTo(HaveOccurred())
	return string(encoded)
}

func askAboutMacRunner(answer *macRunnerAnswer) macRunnerVerdict {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	write := func(name, content string) {
		Expect(os.WriteFile(filepath.Join(dir, name), []byte(content), 0o755)).To(Succeed())
	}
	for attempt, jobs := range answer.attempts {
		missing := 0
		if attempt == 3 {
			missing = answer.missing
		}
		write(fmt.Sprintf("jobs-%d.json", attempt), jobList(jobs, missing))
	}
	for id, reasons := range answer.reasons {
		encoded, err := json.Marshal(append([]macAnnotation{}, reasons...))
		Expect(err).NotTo(HaveOccurred())
		write(fmt.Sprintf("annotations-%d.json", id), string(encoded))
	}
	if answer.earlyIs != "" {
		write("early.json", answer.earlyIs)
	}
	write("gh", macRunnerGitHubCLI)

	script, err := filepath.Abs(filepath.Join("..", "..", macRunnerScript))
	Expect(err).NotTo(HaveOccurred())
	Expect(script).To(BeAnExistingFile())
	output, summary := filepath.Join(dir, "output"), filepath.Join(dir, "summary")
	command := exec.Command(script)
	command.Env = append(os.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GITHUB_REPOSITORY="+macRunnerRepoName, "GITHUB_RUN_ID="+macRunnerTestRun, "GITHUB_RUN_ATTEMPT="+macRunnerTestTry,
		"GITHUB_OUTPUT="+output, "GITHUB_STEP_SUMMARY="+summary, "ANNOTATION_RETRY_SECONDS=0",
		"FAKE_GH_DIR="+dir, "FAKE_GH_EARLY="+answer.early)
	log, runErr := command.CombinedOutput()
	written, _ := os.ReadFile(output)
	summarized, _ := os.ReadFile(summary)
	return macRunnerVerdict{log: string(log), written: string(written), summary: string(summarized), err: runErr}
}

var _ = Describe("the check for an Apple silicon Mac that GitHub never provided", func() {
	When("GitHub never started the Apple silicon install test", func() {
		It("says so to the status check, and says in the run's summary what this leaves untested", func() {
			verdict := askAboutMacRunner(neverStarted())

			Expect(verdict.err).NotTo(HaveOccurred(), verdict.log)
			Expect(verdict.written).To(Equal("missing=true\n"))
			Expect(verdict.summary).To(And(ContainSubstring("not tested on Apple silicon"), ContainSubstring(macInstallJob)))
			Expect(verdict.log).To(ContainSubstring("::warning"))
		})

		DescribeTable("still says so when",
			func(change func(*macRunnerAnswer)) {
				answer := neverStarted()
				change(answer)

				verdict := askAboutMacRunner(answer)

				Expect(verdict.written).To(Equal("missing=true\n"), verdict.log)
			},
			Entry("a re-run left the test alone, so that only an earlier attempt holds the reason", func(a *macRunnerAnswer) { a.carryOver(2, 3) }),
			Entry("the test passed on a Mac in an earlier attempt", func(a *macRunnerAnswer) { a.ranOnMac(2, "success") }),
			Entry("the test failed on a Mac and then passed on one", func(a *macRunnerAnswer) {
				a.ranOnMac(1, "failure")
				a.ranOnMac(2, "success")
			}),
			Entry("an earlier attempt never got as far as the install tests", func(a *macRunnerAnswer) { a.attempts[1] = a.attempts[1][:1] }),
			Entry("GitHub gives the reason a moment after the job", func(a *macRunnerAnswer) { a.early, a.earlyIs = currentReasons, "[]" }),
			Entry("GitHub fails to give the reason at first", func(a *macRunnerAnswer) { a.early = currentReasons }),
			Entry("GitHub fails to list the jobs at first", func(a *macRunnerAnswer) { a.early = currentJobs }),
			Entry("the list of jobs is incomplete at first", func(a *macRunnerAnswer) { a.early, a.earlyIs = currentJobs, jobList(a.attempts[3], 1) }),
			Entry("the list of jobs has no conclusion for the test at first", func(a *macRunnerAnswer) {
				unfinished := attemptWithoutMac(3)
				unfinished[1]["conclusion"] = nil
				a.early, a.earlyIs = currentJobs, jobList(unfinished, 0)
			}),
		)
	})

	DescribeTable("lets nothing pass, and gives a reason, when",
		func(change func(*macRunnerAnswer)) {
			answer := neverStarted()
			change(answer)

			verdict := askAboutMacRunner(answer)

			Expect(verdict.written).To(BeEmpty(), verdict.log)
			Expect(verdict.summary).To(BeEmpty())
			Expect(verdict.log).To(ContainSubstring("check-mac-runner-missing: "))
		},
		Entry("the test started and failed", func(a *macRunnerAnswer) {
			a.ranOnMac(3, "failure")
			a.reasons[307] = []macAnnotation{{"failure", "Process completed with exit code 1."}}
		}),
		Entry("the test timed out while it ran", func(a *macRunnerAnswer) {
			a.ranOnMac(3, "cancelled")
			a.reasons[307] = []macAnnotation{{"failure", "The job has exceeded the maximum execution time of 30m0s"}}
		}),
		Entry("the test failed on a Mac in the attempt before", func(a *macRunnerAnswer) { a.ranOnMac(2, "failure") }),
		Entry("the test failed on a Mac in an attempt before one without a Mac", func(a *macRunnerAnswer) { a.ranOnMac(1, "failure") }),
		Entry("the test was cancelled on a Mac in an earlier attempt", func(a *macRunnerAnswer) { a.ranOnMac(2, "cancelled") }),
		Entry("the test failed in an earlier attempt that has steps and names no runner", func(a *macRunnerAnswer) {
			a.ranOnMac(2, "failure")
			a.mac(2)["runner_id"] = 0
		}),
		Entry("the test failed in an earlier attempt that names a runner and has no steps", func(a *macRunnerAnswer) {
			a.ranOnMac(2, "failure")
			a.mac(2)["steps"] = []map[string]any{}
		}),
		Entry("GitHub can't list the jobs of an earlier attempt", func(a *macRunnerAnswer) { delete(a.attempts, 1) }),
		Entry("a person cancelled it while it waited, and a re-run left it alone", func(a *macRunnerAnswer) {
			a.reasons[207] = []macAnnotation{{"failure", "The run was canceled by @someone."}}
			a.carryOver(2, 3)
		}),
		Entry("a person cancelled it while it waited", func(a *macRunnerAnswer) { a.because("The run was canceled by @someone.") }),
		Entry("a newer push replaced the run while it waited", func(a *macRunnerAnswer) {
			a.because("Canceling since a higher priority waiting request for ci-CI-refs/pull/1/merge exists")
		}),
		Entry("it was skipped", func(a *macRunnerAnswer) { a.mac(3)["conclusion"] = "skipped" }),
		Entry("a runner had taken it", func(a *macRunnerAnswer) { a.mac(3)["runner_id"] = 9 }),
		Entry("GitHub leaves out which runner it had", func(a *macRunnerAnswer) { delete(a.mac(3), "runner_id") }),
		Entry("it had run a step", func(a *macRunnerAnswer) { a.mac(3)["steps"] = []map[string]any{{"name": "Set up job"}} }),
		Entry("GitHub leaves out its steps", func(a *macRunnerAnswer) { delete(a.mac(3), "steps") }),
		Entry("GitHub gives a second reason", func(a *macRunnerAnswer) {
			a.reasons[307] = append(a.reasons[307], macAnnotation{"failure", "The run was canceled by @someone."})
		}),
		Entry("GitHub never gives a reason", func(a *macRunnerAnswer) { a.reasons[307] = a.reasons[307][1:] }),
		Entry("the words are only a notice", func(a *macRunnerAnswer) { a.reasons[307][0].Level = "notice" }),
		Entry("the job without a runner is the Intel Mac's", func(a *macRunnerAnswer) {
			a.attempts[3][1]["name"], a.attempts[3][3]["name"] = a.attempts[3][3]["name"], a.attempts[3][1]["name"]
		}),
		Entry("the install test of another platform failed too", func(a *macRunnerAnswer) { a.attempts[3][2]["conclusion"] = "failure" }),
		Entry("the list of jobs stays incomplete", func(a *macRunnerAnswer) { a.missing = 1 }),
		Entry("the test never gets a conclusion", func(a *macRunnerAnswer) { a.mac(3)["conclusion"] = nil }),
		Entry("no install test is in the list", func(a *macRunnerAnswer) { a.attempts[3] = a.attempts[3][:1] }),
		Entry("GitHub's reason can't be read", func(a *macRunnerAnswer) { delete(a.reasons, 307) }),
	)
})

var _ = Describe("the status check, when an install test did not run", func() {
	const missing = "MAC_RUNNER_MISSING=true"
	var yml string

	BeforeEach(func() { yml = readRepoText(".github/workflows/ci.yml") })

	It("passes when GitHub abandoned the job and the check found that only the Apple silicon Mac was missing", func() {
		Expect(runStatus(yml, "true", leafResults{"npm-install": "abandoned"}, missing)).To(Succeed())
	})

	It("fails when the check did not find that", func() {
		Expect(runStatus(yml, "true", leafResults{"npm-install": "abandoned"}, "MAC_RUNNER_MISSING=")).NotTo(Succeed())
	})

	It("fails for every other result of the install tests, whatever the check found", func() {
		for _, result := range []string{"failure", "cancelled", "skipped"} {
			Expect(runStatus(yml, "true", leafResults{"npm-install": result}, missing)).NotTo(Succeed(), result)
		}
	})

	It("fails when GitHub abandoned any other job", func() {
		for _, name := range needsList(jobBody(yml, "status")) {
			if name != "npm-install" {
				Expect(runStatus(yml, "true", leafResults{name: "abandoned"}, missing)).NotTo(Succeed(), name)
			}
		}
	})

	It("still fails when another job failed as well", func() {
		Expect(runStatus(yml, "true", leafResults{"npm-install": "abandoned", "verify": "failure"}, missing)).NotTo(Succeed())
	})

	It("asks GitHub only about an abandoned install test, with a token that can only read", func() {
		status := workflowNamed("ci.yml").parsed.Jobs["status"]
		steps := jobSteps(workflowJob(yml, "status"))

		Expect(status.Permissions).To(Equal(map[string]string{"contents": "read", "actions": "read", "checks": "read"}))
		Expect(steps).To(HaveLen(3), "runStatus holds the last step")
		uses := steps[0]["uses"]
		Expect(uses).To(And(HavePrefix("actions/checkout@"), MatchRegexp(pinnedToCommit.String())))
		Expect(steps[0]).To(Equal(map[string]any{
			"uses": uses,
			"if":   "needs.npm-install.result == 'abandoned'",
			"with": map[string]any{"persist-credentials": false},
		}))
		Expect(steps[1]).To(Equal(map[string]any{
			"name": "Check whether only the Apple silicon Mac was missing",
			"id":   "mac-runner",
			"if":   "needs.npm-install.result == 'abandoned'",
			"env":  map[string]any{"GH_TOKEN": "${{ github.token }}"},
			"run":  macRunnerScript,
		}))
	})

	It("knows the Apple silicon install test by the name that its matrix gives it", func() {
		var names []string
		for _, row := range workflowNamed("ci.yml").parsed.Jobs["npm-install"].Strategy.Matrix.Include {
			names = append(names, fmt.Sprintf("npm-install (%s, %s, %s)", row["target"], row["runner"], row["suite"]))
		}
		Expect(names).To(ContainElement(macInstallJob))
		Expect(readRepoText(macRunnerScript)).To(ContainSubstring(`"` + macInstallJob + `"`))
	})
})
