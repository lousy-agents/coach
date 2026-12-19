package validationtasks

import (
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the CI jobs that run the split test tasks (#920, S5, S6)", func() {
	var toml, yml string

	BeforeEach(func() {
		toml = readRepoText("mise.toml")
		yml = readRepoText(".github/workflows/ci.yml")
	})

	It("has verify run test-rest-packages, verify-coach run test-rest-coach and verify-policy run test-policy, and no job run test-rest or the whole test task, so no package runs twice (S5)", func() {
		verify := jobRunCommands(yml, "verify")

		Expect(verify).To(ContainElement("mise run test-rest-packages"))
		Expect(jobRunCommands(yml, "verify-coach")).To(Equal([]string{"mise run test-rest-coach"}))
		Expect(jobRunCommands(yml, "verify-policy")).To(Equal([]string{"mise run test-policy"}))
		for _, job := range []string{"verify", "verify-coach", "verify-policy"} {
			Expect(jobRunCommands(yml, job)).NotTo(ContainElement("mise run test"), job)
			Expect(jobRunCommands(yml, job)).NotTo(ContainElement("mise run test-rest"), job)
		}
	})

	It("runs each part of the test task in exactly one job of the workflow, so a part added to a second job runs its packages twice", func() {
		parts := map[string]int{"mise run test-rest-packages": 0, "mise run test-rest-coach": 0, "mise run test-policy": 0}
		for _, job := range leafJobs(yml) {
			for _, run := range jobRunCommands(yml, job) {
				if _, part := parts[run]; part {
					parts[run]++
				}
			}
		}
		for run, jobs := range parts {
			Expect(jobs).To(Equal(1), "%q runs in %d jobs", run, jobs)
		}
	})

	It("keeps verify's checks other than the tests in verify, so splitting the tests drops none of them", func() {
		Expect(jobRunCommands(yml, "verify")).To(ContainElements(
			"mise run gofmt", "mise run go-vet", "mise run tidy-check",
			"mise run acceptance-style-check", "mise run source-layout-check", "mise run test-examples",
		))
	})

	It("keeps test-rest as an aggregator of its two halves that runs nothing itself, so a local run still covers both", func() {
		body := taskSteps(toml, "test-rest")
		Expect(body).NotTo(BeEmpty())
		Expect(dependsList(body)).To(ConsistOf(restHalves), "a half the aggregator does not depend on never runs locally")
		Expect(body).NotTo(MatchRegexp(`(?m)^run\s*=`), "an own run step would run a package a second time")
	})

	DescribeTable("gives each other half the setup verify has, so the halves run in one environment (S5)",
		func(job, task string) {
			verify, other := workflowJob(yml, "verify"), workflowJob(yml, job)
			Expect(other).NotTo(BeNil())

			Expect(other["runs-on"]).To(Equal(verify["runs-on"]))
			Expect(setupSteps(other)).To(Equal(setupSteps(verify)))
			Expect(stepEnv(other, "mise run "+task)).To(Equal(stepEnv(verify, "mise run test-rest-packages")))
		},
		Entry("verify-coach", "verify-coach", "test-rest-coach"),
		Entry("verify-policy", "verify-policy", "test-policy"),
	)

	DescribeTable("lists each half in status.needs, as every leaf must be (S6)",
		func(job string) {
			Expect(needsList(jobBody(yml, "status"))).To(ContainElement(job))
		},
		Entry("verify-coach", "verify-coach"),
		Entry("verify-policy", "verify-policy"),
	)
})

var dependsLine = regexp.MustCompile(`(?m)^depends\s*=\s*\[([^\]]*)\]\s*$`)

// dependsList returns the task names of a task body's one-line `depends` array, decoded as TOML basic strings, or
// nil when the body has no such line: wait_for and depends_post name tasks but do not run them.
func dependsList(body string) []string {
	match := dependsLine.FindStringSubmatch(body)
	if match == nil {
		return nil
	}
	var names []string
	for _, entry := range strings.Split(match[1], ",") {
		if name, err := strconv.Unquote(strings.TrimSpace(entry)); err == nil {
			names = append(names, name)
		}
	}
	return names
}
