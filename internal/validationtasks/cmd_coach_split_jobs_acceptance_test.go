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
		for _, job := range leafJobs(yml) {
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
			"mise run acceptance-style-check", "mise run source-layout-check", "mise run doctor-spec-history",
			"mise run test-examples",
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

	DescribeTable("runs each part's tests unconditionally, with nothing in the job, its test step or the task that can narrow, skip or repeat them, so a green job means its tests ran once",
		func(job, task string) {
			body := workflowJob(yml, job)
			Expect(body).NotTo(BeNil())
			Expect(mapKeys(body)).To(ConsistOf("runs-on", "timeout-minutes", "steps"),
				"if can skip the job, env (GOFLAGS) can narrow go test, strategy can run it twice, continue-on-error can hide it")
			step := jobStepRunning(body, "mise run "+task)
			Expect(step).NotTo(BeNil(), "%s has no step running %s", job, task)
			Expect(mapKeys(step)).To(ConsistOf("name", "run", "env"), "if can skip the step, continue-on-error can hide it")
			Expect(step["env"]).To(Equal(map[string]any{"COACH_REQUIRE_REAL_MISE": "1"}), "any other variable, such as GOFLAGS, reaches go test unseen")
			Expect(taskKeys(toml, task)).To(ConsistOf("description", "run"),
				"depends runs another part in this job, and env or dir changes what go test runs without appearing in its command")
		},
		Entry("verify", "verify", "test-rest-packages"),
		Entry("verify-coach", "verify-coach", "test-rest-coach"),
		Entry("verify-policy", "verify-policy", "test-policy"),
	)

	It("runs both parts of test-rest with no flags beyond the race detector, the timeout and the policy skip, so no filter can narrow them", func() {
		packagesPart, coachPart := restCommands(toml)[0], restCommands(toml)[1]
		Expect(nonPackageFields(packagesPart)).To(Equal([]string{"go", "test", "-race", "-timeout", "25m"}))
		Expect(coachPart).To(Equal("go tool ginkgo --race -p --timeout=25m --skip-file=policy_ ./cmd/coach -- -test.timeout=25m -test.paniconexit0"))
		Expect(policyCommand(toml)).To(Equal("go tool ginkgo --race -p --timeout=25m --fail-on-empty --focus-file=policy_ ./cmd/coach -- -test.run=TestCoachAcceptance"),
			"the policy half takes no flag beyond the race detector, the timeout, fail-on-empty, the policy focus and the entry point")
	})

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
// nil when the body has no such line. Only depends runs its tasks before the aggregator: wait_for runs nothing, and
// depends_post runs after it.
func dependsList(body string) []string {
	match := dependsLine.FindStringSubmatch(body)
	if match == nil {
		return nil
	}
	var names []string
	for _, entry := range strings.Split(match[1], ",") {
		entry = strings.TrimSpace(entry)
		if literal, found := strings.CutPrefix(entry, "'"); found && strings.HasSuffix(literal, "'") {
			names = append(names, strings.TrimSuffix(literal, "'"))
		} else if name, err := strconv.Unquote(entry); err == nil {
			names = append(names, name)
		} else if entry != "" {
			names = append(names, entry)
		}
	}
	return names
}

func jobStepRunning(job map[string]any, run string) map[string]any {
	for _, step := range jobSteps(job) {
		if strings.TrimSpace(stringify(step["run"])) == run {
			return step
		}
	}
	return nil
}

var tomlKey = regexp.MustCompile(`(?m)^([A-Za-z0-9_-]+)\s*=`)

// taskKeys returns the keys of a mise task's table, comments left out. Continuation lines of a multi-line run array
// start with a quote, so they are not read as keys.
func taskKeys(toml, task string) []string {
	var keys []string
	for _, match := range tomlKey.FindAllStringSubmatch(taskSteps(toml, task), -1) {
		keys = append(keys, match[1])
	}
	return keys
}

func mapKeys(value map[string]any) []string {
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	return keys
}

func nonPackageFields(command string) []string {
	var fields []string
	for _, field := range strings.Fields(command) {
		if !strings.HasPrefix(field, "./") {
			fields = append(fields, field)
		}
	}
	return fields
}
