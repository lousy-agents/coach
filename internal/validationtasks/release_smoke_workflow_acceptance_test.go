package validationtasks

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	releaseSmokeWorkflow = ".github/workflows/release-smoke.yml"
	handoffArtifact      = "release-snapshot-archives"
	linuxRunnerLabel     = "ubuntu-24.04"
)

var pinnedToCommit = regexp.MustCompile(`@[0-9a-f]{40}$`)

func workflowNamed(name string) workflowDocument {
	GinkgoHelper()
	workflows, err := readWorkflowDocuments(filepath.Join("..", "..", ".github", "workflows"))
	Expect(err).NotTo(HaveOccurred())
	document, found := findWorkflow(workflows, name)
	Expect(found).To(BeTrue(), "%s must exist", name)
	return document
}

func stepsUsing(steps []parsedWorkflowStep, action string) []parsedWorkflowStep {
	return slices.DeleteFunc(slices.Clone(steps), func(step parsedWorkflowStep) bool {
		return !strings.HasPrefix(step.Uses, action+"@")
	})
}

func stepRunning(steps []parsedWorkflowStep, script string) int {
	return slices.IndexFunc(steps, func(step parsedWorkflowStep) bool { return strings.Contains(step.Run, script) })
}

func jobNames(workflow parsedWorkflow) []string {
	names := make([]string, 0, len(workflow.Jobs))
	for name := range workflow.Jobs {
		names = append(names, name)
	}
	return names
}

func withString(step parsedWorkflowStep, key string) string {
	value, _ := step.With[key].(string)
	return value
}

var _ = Describe("the reusable release smoke workflow (#276, AC-2, AC-9 to AC-12)", func() {
	var smoke workflowDocument

	BeforeEach(func() {
		smoke = workflowNamed("release-smoke.yml")
	})

	It("is called with the archive's name and the runner label", func() {
		var trigger workflowCallTrigger
		Expect(smoke.parsed.On.Decode(&trigger)).To(Succeed())

		Expect(trigger.WorkflowCall).NotTo(BeNil(), "it must be on: workflow_call")
		Expect(trigger.WorkflowCall.Inputs).To(HaveKeyWithValue("archive", workflowCallInput{Required: true, Type: "string"}))
		Expect(trigger.WorkflowCall.Inputs).To(HaveKeyWithValue("runner", workflowCallInput{Required: true, Type: "string"}))
	})

	It("is one job on the runner it is given, with a 15 minute timeout and read-only contents", func() {
		Expect(jobNames(smoke.parsed)).To(ConsistOf("smoke"))
		job := smoke.parsed.Jobs["smoke"]

		Expect(job.RunsOn).To(Equal("${{ inputs.runner }}"))
		Expect(job.TimeoutMinutes).To(Equal(15))
		Expect(job.Permissions).To(Equal(map[string]string{"contents": "read"}))
		Expect(job.Environment).To(BeNil(), "a job that runs a candidate binary has no environment and no secrets")
	})

	It("lets the job itself neither continue on error nor be excused", func() {
		Expect(smoke.parsed.Jobs["smoke"].ContinueOnError).To(BeNil())
	})

	It("pins every action to a commit", func() {
		for _, step := range smoke.parsed.Jobs["smoke"].Steps {
			if step.Uses != "" {
				Expect(step.Uses).To(MatchRegexp(pinnedToCommit.String()), "action %q is not pinned to a commit SHA", step.Uses)
			}
		}
	})

	It("checks out the repository without leaving a credential, downloads the handoff, runs the script, and emits the evidence last", func() {
		steps := smoke.parsed.Jobs["smoke"].Steps
		checkout := stepsUsing(steps, "actions/checkout")
		download := stepsUsing(steps, "actions/download-artifact")
		upload := stepsUsing(steps, "actions/upload-artifact")
		script := stepRunning(steps, releaseArchiveSmokeScript)

		Expect(checkout).To(HaveLen(1))
		Expect(checkout[0].With["persist-credentials"]).To(Equal(false))
		Expect(download).To(HaveLen(1))
		Expect(withString(download[0], "name")).To(Equal(handoffArtifact))
		Expect(upload).To(HaveLen(1))
		Expect(withString(upload[0], "name")).To(Equal("smoke-evidence-${{ inputs.archive }}"))
		Expect(withString(upload[0], "if-no-files-found")).To(Equal("error"))
		Expect(script).To(BeNumerically(">", slices.IndexFunc(steps, func(step parsedWorkflowStep) bool { return strings.HasPrefix(step.Uses, "actions/download-artifact@") })))
		Expect(steps[len(steps)-1].Uses).To(HavePrefix("actions/upload-artifact@"), "the evidence record is the last step")
		Expect(script).To(BeNumerically("<", len(steps)-1))
	})

	It("lets nothing skip or excuse the script or the evidence", func() {
		for _, step := range smoke.parsed.Jobs["smoke"].Steps {
			Expect(step.If).To(BeEmpty(), "step %q has a condition", step.Name)
			Expect(step.ContinueOnError).To(BeNil(), "step %q continues on error", step.Name)
		}
	})

	It("runs the script on the archive and checksums it was handed, with the committed fixture", func() {
		steps := smoke.parsed.Jobs["smoke"].Steps
		run := steps[stepRunning(steps, releaseArchiveSmokeScript)].Run

		Expect(run).To(ContainSubstring("${{ inputs.archive }}"))
		Expect(run).To(ContainSubstring("checksums.txt"))
		Expect(run).To(ContainSubstring(releaseSmokeDirectory))
	})
})

var _ = Describe("the release snapshot hands its archives to the smoke workflow (#276, AC-25, AC-26)", func() {
	var release workflowDocument

	BeforeEach(func() {
		release = workflowNamed("release.yml")
	})

	It("uploads the archives and checksums.txt after GoReleaser builds them, and fails if they are not there", func() {
		steps := release.parsed.Jobs["snapshot"].Steps
		goreleaser := slices.IndexFunc(steps, func(step parsedWorkflowStep) bool {
			return strings.Contains(step.Uses, "goreleaser/goreleaser-action@")
		})
		upload := stepsUsing(steps, "actions/upload-artifact")
		uploadIndex := slices.IndexFunc(steps, func(step parsedWorkflowStep) bool { return strings.HasPrefix(step.Uses, "actions/upload-artifact@") })

		Expect(upload).To(HaveLen(1))
		Expect(uploadIndex).To(BeNumerically(">", goreleaser))
		Expect(upload[0].Uses).To(MatchRegexp(pinnedToCommit.String()))
		Expect(withString(upload[0], "name")).To(Equal(handoffArtifact))
		Expect(withString(upload[0], "path")).To(And(ContainSubstring("dist/"+linuxArchiveName), ContainSubstring("dist/checksums.txt")))
		Expect(withString(upload[0], "if-no-files-found")).To(Equal("error"))
	})

	It("keeps the smoke out of the snapshot job: there is one definition, the reusable workflow", func() {
		for name, job := range release.parsed.Jobs {
			Expect(stepRunning(job.Steps, releaseArchiveSmokeScript)).To(Equal(-1), "job %q runs the smoke script itself", name)
		}
	})

	It("calls the reusable workflow once per matrix row, after the snapshot, under the snapshot's condition", func() {
		job := release.parsed.Jobs["smoke"]

		Expect(job.Uses).To(Equal("./" + releaseSmokeWorkflow))
		Expect(job.Needs.Value).To(Equal("snapshot"))
		Expect(job.If).To(Equal(release.parsed.Jobs["snapshot"].If))
		Expect(job.Strategy.Matrix.Include).To(Equal([]map[string]string{{"archive": linuxArchiveName, "runner": linuxRunnerLabel}}))
		Expect(job.With).To(Equal(map[string]string{"archive": "${{ matrix.archive }}", "runner": "${{ matrix.runner }}"}))
		Expect(job.Permissions).To(Equal(map[string]string{"contents": "read"}))
	})

	It("lets neither the snapshot job nor the smoke job continue on error", func() {
		Expect(release.parsed.Jobs["snapshot"].ContinueOnError).To(BeNil())
		Expect(release.parsed.Jobs["smoke"].ContinueOnError).To(BeNil())
	})

	It("adds only that job, and leaves the tag release job without the smoke", func() {
		Expect(jobNames(release.parsed)).To(ConsistOf(slices.Concat([]string{"snapshot", "smoke", gateJobName, "release"}, npmReleaseJobs, noshowReleaseJobs)))
		Expect(release.parsed.Jobs["release"].Uses).To(BeEmpty())
		Expect(stepsUsing(release.parsed.Jobs["release"].Steps, "actions/upload-artifact")).To(BeEmpty())
	})

	It("reruns the snapshot when the workflow, the scripts, the fixture or the expectations change", func() {
		triggers, err := decodeWorkflowTriggers(release.parsed.On)
		Expect(err).NotTo(HaveOccurred())

		Expect(triggers.PullRequest.Paths).To(ContainElements(
			releaseSmokeWorkflow, releaseArchiveSmokeScript, smokeFixtureBuilderScript, releaseSmokeDirectory+"/**"))
	})
})
