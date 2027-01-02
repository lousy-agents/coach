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

		It("fails if ci.yml lacks a mise step, any jdx/mise-action step omits with.version at or above mise.toml min_version, or workflows drift on the action digest", func() {
			expectAllWorkflowsMiseActionPinnedAtOrAboveMinVersion(workflows, toml)
		})

		It("fails if release.yml omits mise.toml from pull_request.paths, omits Go-provisioning mise setup and version check before GoReleaser, or fails to lock GOTOOLCHAIN=local", func() {
			expectReleaseWorkflowUsesMiseForGo(workflows)
		})
	})
})

func expectAllWorkflowsMiseActionPinnedAtOrAboveMinVersion(workflows []workflowDocument, toml string) {
	minVersion := miseTomlMinVersion(toml)
	Expect(minVersion).NotTo(BeEmpty(),
		"mise.toml must declare min_version so the CI pin has a floor to be checked against")

	ciMiseSteps := 0
	var unpinned []string
	miseActionRefs := make(map[string][]string)
	pinnedVersions := make(map[string]bool)
	for _, wf := range workflows {
		for jobName, job := range wf.parsed.Jobs {
			for idx, step := range job.Steps {
				if !isMiseActionUses(step.Uses) {
					continue
				}
				if wf.name == "ci.yml" {
					ciMiseSteps++
				}
				location := fmt.Sprintf("%s job %s step %d (%s)", wf.name, jobName, idx+1, step.Uses)
				miseActionRefs[strings.TrimSpace(step.Uses)] = append(miseActionRefs[strings.TrimSpace(step.Uses)], location)
				version, ok := stepWithString(step, "version")
				if ok && !isRealMiseLeg(jobName) {
					pinnedVersions[version] = true
				}
				if !ok || !calverAtLeast(version, minVersion) {
					unpinned = append(unpinned, location)
				}
			}
		}
	}

	Expect(ciMiseSteps).To(BeNumerically(">", 0),
		"ci.yml must contain jdx/mise-action steps or this spec cannot catch an unpinned install")

	Expect(unpinned).To(BeEmpty(),
		"%d jdx/mise-action step(s) omit a with.version input at or above mise.toml min_version %q:\n%s",
		len(unpinned), minVersion, strings.Join(unpinned, "\n"))

	Expect(pinnedVersions).To(HaveLen(1),
		"all workflows must pin the same jdx/mise-action with.version; found %v", pinnedVersions)

	Expect(miseActionRefs).To(HaveLen(1),
		"all workflows must pin the same jdx/mise-action digest; found %d distinct refs: %v",
		len(miseActionRefs), miseActionRefs)
}

func expectReleaseWorkflowUsesMiseForGo(workflows []workflowDocument) {
	releaseWf, ok := findWorkflow(workflows, "release.yml")
	Expect(ok).To(BeTrue(), "release.yml must exist in .github/workflows")

	triggers, err := decodeWorkflowTriggers(releaseWf.parsed.On)
	Expect(err).NotTo(HaveOccurred())
	Expect(triggers.PullRequest).NotTo(BeNil(),
		"release.yml must define on.pull_request")
	Expect(triggers.PullRequest.Paths).To(ContainElement("mise.toml"),
		"release.yml on.pull_request.paths must include mise.toml so Go pin bumps trigger snapshot builds")
	Expect(triggers.PullRequest.Paths).To(ContainElement(goVersionVerifierPath),
		"release.yml on.pull_request.paths must include %s so verifier-only changes trigger snapshot builds",
		goVersionVerifierPath)

	for _, jobName := range []string{"snapshot", "release"} {
		job, exists := releaseWf.parsed.Jobs[jobName]
		Expect(exists).To(BeTrue(), "release.yml must define job %q", jobName)
		Expect(jobProvisionsAndVerifiesGoBeforeGoReleaser(job)).To(BeTrue(),
			"release.yml job %q must provision Go via jdx/mise-action and invoke %s before goreleaser/goreleaser-action",
			jobName, goVersionVerifierPath)
		Expect(jobLocksGoToolchainLocal(releaseWf.parsed.Env, job.Env)).To(BeTrue(),
			"release.yml job %q must set GOTOOLCHAIN=local (at workflow or job env) so Go cannot silently switch toolchains",
			jobName)
	}
}
