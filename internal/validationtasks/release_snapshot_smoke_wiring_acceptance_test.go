package validationtasks

import (
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const linuxSnapshotArchive = "dist/coach_linux_x86_64.tar.gz"

func stepRunsSmokeOn(step parsedWorkflowStep, archive string) bool {
	for _, line := range strings.Split(step.Run, "\n") {
		if strings.TrimSpace(line) == releaseArchiveSmokeScript+" "+archive {
			return true
		}
	}
	return false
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
		goreleaser, smoke := -1, -1
		for i, step := range steps {
			if strings.Contains(step.Uses, "goreleaser/goreleaser-action@") {
				goreleaser = i
			}
			if stepRunsSmokeOn(step, linuxSnapshotArchive) {
				smoke = i
			}
		}

		Expect(goreleaser).To(BeNumerically(">=", 0))
		Expect(smoke).To(BeNumerically(">", goreleaser), "the smoke step must follow the GoReleaser snapshot step")
	})

	It("lets the smoke step fail the job", func() {
		var smoke []parsedWorkflowStep
		for _, step := range release.parsed.Jobs["snapshot"].Steps {
			if stepRunsSmokeOn(step, linuxSnapshotArchive) {
				smoke = append(smoke, step)
			}
		}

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
		var names []string
		for name := range release.parsed.Jobs {
			names = append(names, name)
		}

		Expect(names).To(ConsistOf("snapshot", "release"))
	})

	It("leaves the tag release job without the smoke step", func() {
		for _, step := range release.parsed.Jobs["release"].Steps {
			Expect(stepRunsSmokeOn(step, linuxSnapshotArchive)).To(BeFalse(), "the release job's gate is the rest of #276")
		}
	})
})
