package validationtasks

import (
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const linuxSnapshotArchive = "dist/coach_linux_x86_64.tar.gz"

func stepRunsSmokeOn(step parsedWorkflowStep, archive string) bool {
	return slices.ContainsFunc(strings.Split(step.Run, "\n"), func(line string) bool {
		return strings.TrimSpace(line) == releaseArchiveSmokeScript+" "+archive
	})
}

func runsLinuxSmoke(step parsedWorkflowStep) bool { return stepRunsSmokeOn(step, linuxSnapshotArchive) }

func isGoReleaserStep(step parsedWorkflowStep) bool {
	return strings.Contains(step.Uses, "goreleaser/goreleaser-action@")
}

func jobNames(workflow parsedWorkflow) []string {
	names := make([]string, 0, len(workflow.Jobs))
	for name := range workflow.Jobs {
		names = append(names, name)
	}
	return names
}

var _ = Describe("the release snapshot runs the packaged Linux binary (#276)", func() {
	var release workflowDocument

	BeforeEach(func() {
		workflows, err := readWorkflowDocuments(filepath.Join("..", "..", ".github", "workflows"))
		Expect(err).NotTo(HaveOccurred())
		var found bool
		release, found = findWorkflow(workflows, "release.yml")
		Expect(found).To(BeTrue(), "release.yml must exist")
	})

	It("runs the smoke script on the linux_x86_64 archive in a step after GoReleaser builds it", func() {
		steps := release.parsed.Jobs["snapshot"].Steps
		goreleaser := slices.IndexFunc(steps, isGoReleaserStep)
		smoke := slices.IndexFunc(steps, runsLinuxSmoke)

		Expect(goreleaser).To(BeNumerically(">=", 0))
		Expect(smoke).To(BeNumerically(">", goreleaser), "the smoke step must follow the GoReleaser snapshot step")
	})

	It("lets the smoke step fail the job", func() {
		smoke := slices.DeleteFunc(slices.Clone(release.parsed.Jobs["snapshot"].Steps), func(step parsedWorkflowStep) bool {
			return !runsLinuxSmoke(step)
		})

		Expect(smoke).To(HaveLen(1), "the snapshot job must run the smoke exactly once")
		Expect(smoke[0].ContinueOnError).To(BeNil(), "continue-on-error would let a failed smoke pass the job")
		Expect(smoke[0].If).To(BeEmpty(), "a condition could skip the smoke")
	})

	It("reruns the snapshot when the smoke script changes", func() {
		triggers, err := decodeWorkflowTriggers(release.parsed.On)
		Expect(err).NotTo(HaveOccurred())

		Expect(triggers.PullRequest.Paths).To(ContainElement(releaseArchiveSmokeScript))
	})

	It("adds no job: the smoke is a step of the snapshot job", func() {
		Expect(jobNames(release.parsed)).To(ConsistOf("snapshot", "release"))
	})

	It("leaves the tag release job without the smoke step", func() {
		Expect(slices.IndexFunc(release.parsed.Jobs["release"].Steps, runsLinuxSmoke)).To(Equal(-1), "the release job's gate is the rest of #276")
	})
})
