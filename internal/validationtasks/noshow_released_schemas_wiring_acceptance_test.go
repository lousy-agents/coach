package validationtasks

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("noshow-released-schemas wiring (#1464)", func() {
	It("has a task that runs the check on the repository", func() {
		toml := readRepoText("mise.toml")
		Expect(taskSteps(toml, "noshow-released-schemas")).To(
			MatchRegexp(`(?m)^run = "\.github/scripts/check-noshow-released-schemas\.sh \."$`))
		Expect(taskKeys(toml, "noshow-released-schemas")).To(ConsistOf("description", "run"))
	})

	It("runs the task in the required verify job, in a step that nothing can skip or excuse", func() {
		step := jobStepRunning(workflowJob(readRepoText(".github/workflows/ci.yml"), "verify"), "mise run noshow-released-schemas")

		Expect(step).NotTo(BeNil(), "a task no job runs never gates a merge")
		Expect(mapKeys(step)).To(ConsistOf("name", "run"))
	})

	It("runs on pull requests, in the merge queue and on main", func() {
		yml := readRepoText(".github/workflows/ci.yml")
		Expect(yml).To(MatchRegexp(`(?m)^  pull_request:$`))
		Expect(yml).To(MatchRegexp(`(?m)^  merge_group:$`))
		Expect(yml).To(MatchRegexp(`(?m)^  push:\n    branches: \[main\]$`))
	})
})
