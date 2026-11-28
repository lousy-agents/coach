package validationtasks

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var miseTomlMinVersionPattern = regexp.MustCompile(`(?m)^min_version\s*=\s*"([^"]+)"`)

var _ = Describe("CI mise-action version pin", func() {
	var workflows []workflowDocument
	var toml string

	BeforeEach(func() {
		var err error
		workflows, err = readWorkflowDocuments(filepath.Join("..", "..", ".github", "workflows"))
		Expect(err).NotTo(HaveOccurred())
		Expect(workflows).NotTo(BeEmpty())

		raw, err := os.ReadFile(filepath.Join("..", "..", "mise.toml"))
		Expect(err).NotTo(HaveOccurred())
		toml = string(raw)
	})

	When("the acceptance suite runs", func() {
		It("fails if any workflow uses actions/setup-go or actions/setup-node", func() {
			var forbidden []string
			for _, wf := range workflows {
				forbidden = append(forbidden, forbiddenSetupActions(wf)...)
			}
			Expect(forbidden).To(BeEmpty(),
				"workflows must use jdx/mise-action instead of actions/setup-go or actions/setup-node:\n%s",
				strings.Join(forbidden, "\n"))
		})

		It("fails if any jdx/mise-action step across all workflows omits a with.version input equal to mise.toml min_version", func() {
			expectAllWorkflowsMiseActionPinnedToMinVersion(workflows, toml)
		})

		It("fails if release.yml omits mise.toml from pull_request.paths or omits Go-provisioning mise setup before GoReleaser in snapshot or release", func() {
			expectReleaseWorkflowUsesMiseForGo(workflows)
		})
	})
})

func expectAllWorkflowsMiseActionPinnedToMinVersion(workflows []workflowDocument, toml string) {
	minVersion := miseTomlMinVersion(toml)
	Expect(minVersion).NotTo(BeEmpty(),
		"mise.toml must declare min_version so the CI pin has a source of truth")

	miseStepCount := 0
	var unpinned []string
	for _, wf := range workflows {
		for jobName, job := range wf.parsed.Jobs {
			for idx, step := range job.Steps {
				if !isMiseActionUses(step.Uses) {
					continue
				}
				miseStepCount++
				version, ok := stepWithString(step, "version")
				if !ok || version != minVersion {
					unpinned = append(unpinned, fmt.Sprintf("%s job %s step %d (%s)", wf.name, jobName, idx+1, step.Uses))
				}
			}
		}
	}

	Expect(miseStepCount).To(BeNumerically(">", 0),
		"workflows must contain jdx/mise-action steps or this spec cannot catch an unpinned install")

	Expect(unpinned).To(BeEmpty(),
		"%d jdx/mise-action step(s) omit a with.version input equal to mise.toml min_version %q:\n%s",
		len(unpinned), minVersion, strings.Join(unpinned, "\n"))
}

func expectReleaseWorkflowUsesMiseForGo(workflows []workflowDocument) {
	releaseWf, ok := findWorkflow(workflows, "release.yml")
	Expect(ok).To(BeTrue(), "release.yml must exist in .github/workflows")

	Expect(releaseWf.parsed.On.PullRequest).NotTo(BeNil(),
		"release.yml must define on.pull_request")
	Expect(releaseWf.parsed.On.PullRequest.Paths).To(ContainElement("mise.toml"),
		"release.yml on.pull_request.paths must include mise.toml so Go pin bumps trigger snapshot builds")

	for _, jobName := range []string{"snapshot", "release"} {
		job, exists := releaseWf.parsed.Jobs[jobName]
		Expect(exists).To(BeTrue(), "release.yml must define job %q", jobName)
		Expect(jobProvisionsGoBeforeGoReleaser(job)).To(BeTrue(),
			"release.yml job %q must provision Go via jdx/mise-action before its goreleaser/goreleaser-action step",
			jobName)
	}
}
