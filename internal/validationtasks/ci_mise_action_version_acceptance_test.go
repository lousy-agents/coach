package validationtasks

import (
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
				forbidden = append(forbidden, forbiddenSetupActionSteps(wf)...)
			}
			Expect(forbidden).To(BeEmpty(),
				"workflows must use jdx/mise-action instead of actions/setup-go or actions/setup-node:\n%s",
				strings.Join(forbidden, "\n"))
		})

		It("fails if any jdx/mise-action step across all workflows omits a version input equal to mise.toml min_version", func() {
			expectAllWorkflowsMiseActionPinnedToMinVersion(workflows, toml)
		})
	})
})

func expectAllWorkflowsMiseActionPinnedToMinVersion(workflows []workflowDocument, toml string) {
	minVersion := miseTomlMinVersion(toml)
	Expect(minVersion).NotTo(BeEmpty(),
		"mise.toml must declare min_version so the CI pin has a source of truth")

	requiredMiseWorkflows := map[string]bool{
		"ci.yml":      false,
		"release.yml": false,
	}

	var unpinned []string
	for _, wf := range workflows {
		steps := miseActionStepBodies(wf.body)
		if _, required := requiredMiseWorkflows[wf.name]; required && len(steps) > 0 {
			requiredMiseWorkflows[wf.name] = true
		}
		for _, step := range steps {
			version, ok := miseActionVersion(step)
			if !ok || version != minVersion {
				unpinned = append(unpinned, wf.name+":\n"+step)
			}
		}
	}

	for name, seen := range requiredMiseWorkflows {
		Expect(seen).To(BeTrue(),
			"%s must contain jdx/mise-action steps or this spec cannot catch an unpinned install", name)
	}

	Expect(unpinned).To(BeEmpty(),
		"%d jdx/mise-action step(s) omit a version input equal to mise.toml min_version %q:\n%s",
		len(unpinned), minVersion, strings.Join(unpinned, "\n\n"))
}
