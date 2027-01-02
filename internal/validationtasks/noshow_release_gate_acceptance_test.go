package validationtasks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	noshowGateScript = "verify-noshow-release.sh"
	releasedSHA      = "0123456789012345678901234567890123456789"
)

// fakeNoshowGitHubCLI stands in for `gh api`: it serves the environment, the desktop workflow's runs and each run's
// jobs from files, and fails for a file that is not there, as GitHub answers 404.
const fakeNoshowGitHubCLI = `#!/bin/sh
[ "$1" = api ] || { echo "fake gh: unexpected command $1" >&2; exit 2; }
case "$2" in
*/environments/noshow-release) file=environment.json ;;
*/environments/noshow-release/deployment-branch-policies*) file=policies.json ;;
*/actions/workflows/noshow-install-desktop.yml/runs\?*head_sha=` + releasedSHA + `*) file=runs.json ;;
*/actions/runs/*/jobs\?*)
  id="${2#*/actions/runs/}"
  file="jobs-${id%%/*}.json" ;;
*) echo "fake gh: unexpected path $2" >&2; exit 2 ;;
esac
[ -f "$FAKE_GH_DIR/$file" ] || { echo "fake gh: HTTP 404" >&2; exit 1; }
cat "$FAKE_GH_DIR/$file"
`

type noshowGate struct {
	environment any
	policies    []any
	noRuns      bool
	repository  string
	runs        []ciRun
	jobs        []gateJob
	noJobs      bool
	answers     map[string]string
	outputFile  string
}

func desktopRun() ciRun {
	return qualifyingRun(21, releasedSHA).
		with("path", ".github/workflows/noshow-install-desktop.yml").
		with("event", "workflow_dispatch")
}

// desktopJobs names the jobs of the manual workflow as GitHub names them, from its matrix.
func desktopJobs() []gateJob {
	GinkgoHelper()
	jobs := []gateJob{{Name: "pack", Conclusion: "success"}}
	for _, row := range workflowNamed(noshowManual).parsed.Jobs["install"].Strategy.Matrix.Include {
		jobs = append(jobs, gateJob{Name: fmt.Sprintf("install (%s, %s)", row["target"], row["runner"]), Conclusion: "success"})
	}
	Expect(jobs).To(HaveLen(5))
	return jobs
}

func versionTags() []any {
	return []any{map[string]any{"name": "v*", "type": "tag"}}
}

func reviewedEnvironment() any {
	return map[string]any{"deployment_branch_policy": map[string]any{"custom_branch_policies": true}, "protection_rules": []any{
		map[string]any{"type": "branch_policy"},
		map[string]any{"type": "required_reviewers", "reviewers": []any{map[string]any{"type": "User"}}},
	}}
}

func (g noshowGate) run(arguments ...string) (string, error) {
	GinkgoHelper()
	folder := GinkgoT().TempDir()
	write := func(name string, value any) {
		content, err := json.Marshal(value)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(folder, name), content, 0o644)).To(Succeed())
	}
	if g.environment != nil {
		write("environment.json", g.environment)
	}
	write("policies.json", map[string]any{"total_count": len(g.policies), "branch_policies": g.policies})
	if !g.noRuns {
		write("runs.json", map[string]any{"workflow_runs": g.runs})
	}
	if !g.noJobs {
		write("jobs-21.json", map[string]any{"total_count": len(g.jobs), "jobs": g.jobs})
	}
	for name, answer := range g.answers {
		Expect(os.WriteFile(filepath.Join(folder, name), []byte(answer), 0o644)).To(Succeed())
	}
	Expect(os.WriteFile(filepath.Join(folder, "gh"), []byte(fakeNoshowGitHubCLI), 0o755)).To(Succeed())
	script, err := filepath.Abs(filepath.Join("..", "..", ".github", "scripts", noshowGateScript))
	Expect(err).NotTo(HaveOccurred())
	Expect(script).To(BeAnExistingFile())
	command := exec.Command(script, arguments...)
	command.Env = append(os.Environ(),
		"PATH="+folder+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GITHUB_REPOSITORY="+g.repository,
		"FAKE_GH_DIR="+folder,
		"GITHUB_OUTPUT="+g.outputFile,
	)
	output, runErr := command.CombinedOutput()
	return string(output), runErr
}

var _ = Describe("the gate before noshow-scan's packages are published (#1611)", func() {
	var gate noshowGate

	BeforeEach(func() {
		gate = noshowGate{environment: reviewedEnvironment(), policies: versionTags(), repository: gateRepository, outputFile: filepath.Join(GinkgoT().TempDir(), "output"), runs: []ciRun{desktopRun()}, jobs: desktopJobs()}
	})

	It("passes when a maintainer must approve, and the installs passed on the released commit", func() {
		output, err := gate.run(releasedSHA)

		Expect(err).NotTo(HaveOccurred(), output)
		Expect(output).To(ContainSubstring("/actions/runs/21"))
	})

	It("names the tested run, whose packages the release is compared with", func() {
		output, err := gate.run(releasedSHA)

		Expect(err).NotTo(HaveOccurred(), output)
		written, err := os.ReadFile(gate.outputFile)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(written)).To(Equal("run=21\n"))
	})

	It("passes when a later run failed but an earlier one passed", func() {
		gate.runs = []ciRun{desktopRun().with("id", 22).with("conclusion", "failure"), desktopRun()}

		output, err := gate.run(releasedSHA)

		Expect(err).NotTo(HaveOccurred(), output)
	})

	DescribeTable("refuses, and says why",
		func(change func(*noshowGate), says string) {
			change(&gate)

			output, err := gate.run(releasedSHA)

			Expect(err).To(HaveOccurred(), output)
			Expect(output).To(ContainSubstring(says))
		},
		Entry("the environment is not there", func(g *noshowGate) { g.environment = nil }, "noshow-release"),
		Entry("nobody must approve", func(g *noshowGate) { g.environment = map[string]any{"protection_rules": []any{}} }, "required reviewer"),
		Entry("the rule names no reviewer", func(g *noshowGate) {
			g.environment = map[string]any{"protection_rules": []any{map[string]any{"type": "required_reviewers", "reviewers": []any{}}}}
		}, "required reviewer"),
		Entry("any ref may use the environment", func(g *noshowGate) {
			g.environment = map[string]any{"protection_rules": reviewedEnvironment().(map[string]any)["protection_rules"]}
		}, "v* tags"),
		Entry("the environment has no tag rule", func(g *noshowGate) { g.policies = nil }, "v* tags"),
		Entry("the environment also allows a branch", func(g *noshowGate) {
			g.policies = append(g.policies, map[string]any{"name": "main", "type": "branch"})
		}, "v* tags"),
		Entry("the rule is for a branch named like a tag", func(g *noshowGate) {
			g.policies = []any{map[string]any{"name": "v*", "type": "branch"}}
		}, "v* tags"),
		Entry("the repository is not named", func(g *noshowGate) { g.repository = "" }, "GITHUB_REPOSITORY"),
		Entry("the runs cannot be listed", func(g *noshowGate) { g.noRuns = true }, "could not list the runs"),
		Entry("the jobs answer is empty", func(g *noshowGate) { g.answers = map[string]string{"jobs-21.json": ""} }, "empty or partial"),
		Entry("the jobs answer is cut off", func(g *noshowGate) { g.answers = map[string]string{"jobs-21.json": `{"total_count":5,"jobs":[`} }, "cannot be read"),
		Entry("the jobs answer lists no jobs", func(g *noshowGate) { g.answers = map[string]string{"jobs-21.json": `{"total_count":0,"jobs":[]}`} }, "empty or partial"),
		Entry("the jobs answer is another object", func(g *noshowGate) { g.answers = map[string]string{"jobs-21.json": `{}`} }, "empty or partial"),
		Entry("the runs answer is cut off", func(g *noshowGate) { g.answers = map[string]string{"runs.json": `{"workflow_runs":[`} }, "could not read the runs"),
		Entry("the environment answer is empty", func(g *noshowGate) { g.answers = map[string]string{"environment.json": ""} }, "required reviewer"),
		Entry("the tag rules answer is empty", func(g *noshowGate) { g.answers = map[string]string{"policies.json": ""} }, "v* tags"),
		Entry("the tag rules are only a first page", func(g *noshowGate) {
			g.answers = map[string]string{"policies.json": `{"total_count":2,"branch_policies":[{"name":"v*","type":"tag"}]}`}
		}, "v* tags"),
		Entry("the jobs answer holds fewer jobs than GitHub counts", func(g *noshowGate) {
			content, err := json.Marshal(map[string]any{"total_count": len(g.jobs) + 1, "jobs": g.jobs})
			Expect(err).NotTo(HaveOccurred())
			g.answers = map[string]string{"jobs-21.json": string(content)}
		}, "empty or partial"),
		Entry("no run exists", func(g *noshowGate) { g.runs = nil }, "noshow-install-desktop.yml"),
		Entry("the run failed", func(g *noshowGate) { g.runs[0] = g.runs[0].with("conclusion", "failure") }, "noshow-install-desktop.yml"),
		Entry("the run has not ended", func(g *noshowGate) { g.runs[0] = g.runs[0].with("status", "in_progress") }, "noshow-install-desktop.yml"),
		Entry("the run is of another commit", func(g *noshowGate) { g.runs[0] = g.runs[0].with("head_sha", "ffff") }, "noshow-install-desktop.yml"),
		Entry("the run is of another workflow", func(g *noshowGate) { g.runs[0] = g.runs[0].with("path", ".github/workflows/ci.yml") }, "noshow-install-desktop.yml"),
		Entry("the run was not started by hand", func(g *noshowGate) { g.runs[0] = g.runs[0].with("event", "pull_request") }, "noshow-install-desktop.yml"),
		Entry("the run is of a fork", func(g *noshowGate) {
			g.runs[0] = g.runs[0].with("head_repository", map[string]any{"full_name": "someone/coach"})
		}, "noshow-install-desktop.yml"),
		Entry("its jobs cannot be listed", func(g *noshowGate) { g.noJobs = true }, "jobs"),
		Entry("the pack job is missing", func(g *noshowGate) { g.jobs = g.jobs[1:] }, "pack"),
		Entry("a platform is missing", func(g *noshowGate) {
			g.jobs = slices.DeleteFunc(g.jobs, func(job gateJob) bool { return job.Name == "install (win32-arm64, windows-11-arm)" })
		}, "win32-arm64"),
		Entry("a job was skipped", func(g *noshowGate) { g.jobs[2].Conclusion = "skipped" }, "skipped"),
	)

	It("refuses to run without the released commit", func() {
		output, err := gate.run()

		Expect(err).To(HaveOccurred(), output)
		Expect(output).To(ContainSubstring("usage"))
	})
})
