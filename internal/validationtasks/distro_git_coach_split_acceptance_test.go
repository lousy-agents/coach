package validationtasks

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var distroLegs = []string{"distro-git", "distro-git-coach", "distro-git-policy"}

const (
	distroTestPrefix   = "mise exec -- go run ./cmd/acceptance-ci-env -timeout 25m "
	distroGinkgoPrefix = "mise exec -- go run ./cmd/acceptance-ci-env ginkgo -p --timeout=25m "
)

var _ = Describe("the distro-git legs, split in three like the verify jobs", func() {
	var toml, yml string

	BeforeEach(func() {
		toml = readRepoText("mise.toml")
		yml = readRepoText(".github/workflows/ci.yml")
	})

	It("runs the packages half in distro-git, cmd/coach outside the policy files in distro-git-coach, and the policy files in distro-git-policy, one command each", func() {
		packages := distroCommands(yml, "distro-git")
		Expect(packages).To(HaveLen(1))
		Expect(packages[0]).To(Equal(distroTestPrefix+strings.Join(packageArguments(restCommands(toml)[0]), " ")),
			"the packages command names test-rest-packages' packages and takes no flag but the timeout")

		Expect(distroCommands(yml, "distro-git-coach")).To(Equal([]string{distroGinkgoPrefix + "--skip-file=policy_ ./cmd/coach -- -test.timeout=25m -test.paniconexit0"}))
		Expect(distroCommands(yml, "distro-git-policy")).To(Equal([]string{distroGinkgoPrefix + "--fail-on-empty --focus-file=policy_ ./cmd/coach -- -test.run=TestCoachAcceptance"}))
	})

	DescribeTable("runs each leg's tests unconditionally, with nothing in the job or its test step that can skip, narrow or repeat them",
		func(job string) {
			body := workflowJob(yml, job)
			Expect(body).NotTo(BeNil())
			Expect(mapKeys(body)).To(ConsistOf("needs", "if", "runs-on", "container", "timeout-minutes", "env", "steps"),
				"strategy can run the leg twice, continue-on-error can hide it, defaults can change its shell")
			Expect(body["needs"]).To(Equal("plan"))
			Expect(body["if"]).To(Equal("needs.plan.outputs.slow == 'true'"))
			Expect(body["container"]).To(Equal("ubuntu:24.04"), "a container env or options key reaches go test unseen")
			Expect(body["env"]).To(Equal(map[string]any{"COACH_CI_GIT_VERSION": "2.43.0"}),
				"acceptance-ci-env passes its environment to go test, so any other variable, such as GOFLAGS, narrows it unseen")

			commands := distroCommands(yml, job)
			Expect(commands).To(HaveLen(1))
			step := jobStepRunning(body, commands[0])
			Expect(step).NotTo(BeNil())
			Expect(mapKeys(step)).To(ConsistOf("name", "run"), "if can skip the step, env can narrow it, continue-on-error can hide it")
		},
		Entry("distro-git", "distro-git"),
		Entry("distro-git-coach", "distro-git-coach"),
		Entry("distro-git-policy", "distro-git-policy"),
	)

	DescribeTable("sets up each leg as distro-git does, and distro-git sets up nothing that outlives its own step",
		func(job string) {
			distro, leg := workflowJob(yml, "distro-git"), workflowJob(yml, job)
			Expect(leg).NotTo(BeNil())
			Expect(leg["runs-on"]).To(Equal(distro["runs-on"]))
			Expect(distroSetupSteps(leg)).To(Equal(distroSetupSteps(distro)))

			var uses, runs []string
			for _, step := range jobSteps(leg) {
				if strings.Contains(stringify(step["run"]), distroCommandWord) {
					continue
				}
				if step["uses"] != nil {
					action := strings.SplitN(stringify(step["uses"]), "@", 2)[0]
					uses = append(uses, action)
					if action == "jdx/mise-action" {
						with, _ := step["with"].(map[string]any)
						Expect(mapKeys(with)).To(ConsistOf("version", "install_args", "experimental"))
					} else {
						Expect(mapKeys(step)).To(ConsistOf("uses"), "a checkout input such as sparse-checkout changes the tree the tests build")
					}
					continue
				}
				Expect(mapKeys(step)).To(ConsistOf("name", "run"), "a setup step's if or env changes the machine the tests run on")
				runs = append(runs, stringify(step["run"]))
			}
			Expect(uses).To(Equal([]string{"actions/checkout", "jdx/mise-action"}))
			Expect(runs).To(Equal([]string{
				"apt-get update && apt-get install -y --no-install-recommends git ca-certificates curl xz-utils build-essential jq python3 strace",
				`git config --global --add safe.directory "$GITHUB_WORKSPACE"`,
			}), "a setup step that writes GITHUB_ENV or GITHUB_PATH changes what the test step runs")
		},
		Entry("distro-git", "distro-git"),
		Entry("distro-git-coach", "distro-git-coach"),
		Entry("distro-git-policy", "distro-git-policy"),
	)

	It("lists every distro leg in status.needs and in the slow tier status may skip", func() {
		for _, leg := range distroLegs {
			Expect(needsList(jobBody(yml, "status"))).To(ContainElement(leg))
			Expect(slowTierJobs).To(ContainElement(leg))
		}
	})

	It("is named by AGENTS.md and by the CI document", func() {
		Expect(readRepoText("AGENTS.md")).To(ContainSubstring("`distro-git-coach`"))
		Expect(readRepoText("docs/development/validation-and-ci.md")).To(ContainSubstring("`distro-git-coach`"))
	})
})
