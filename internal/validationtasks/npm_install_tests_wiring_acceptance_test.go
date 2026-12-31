package validationtasks

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var npmInstallJobs = []string{"npm-test-packages", "npm-install", "npm-install-alpine"}

const installTestTools = "internal/npmpackages/installtests/tools/package.json"

// runs returns the job's one step whose command starts with the given words.
func (job parsedWorkflowJob) runs(command string) parsedWorkflowStep {
	GinkgoHelper()
	index := slices.IndexFunc(job.Steps, func(step parsedWorkflowStep) bool { return strings.HasPrefix(step.Run, command) })
	Expect(index).To(BeNumerically(">=", 0), "no step runs %q", command)
	Expect(job.Steps[index].ContinueOnError).To(BeNil())
	return job.Steps[index]
}

// versionLimitsFor returns the versions that Renovate may give each dependency of the file, where a rule limits them.
func versionLimitsFor(file string) map[string]string {
	limits := map[string]string{}
	for _, rule := range readRenovateConfigForScaffolds().PackageRules {
		files, _ := rule["matchFileNames"].([]any)
		names, _ := rule["matchDepNames"].([]any)
		limit, limited := rule["allowedVersions"].(string)
		if !limited || !slices.Contains(files, any(file)) {
			continue
		}
		for _, name := range names {
			limits[name.(string)] = limit
		}
	}
	return limits
}

var _ = Describe("npm install tests in CI", func() {
	var (
		ci   parsedWorkflow
		toml string
	)

	BeforeEach(func() {
		ci = workflowNamed("ci.yml").parsed
		toml = readRepoText("mise.toml")
	})

	When("a pull request could publish by mistake", func() {
		It("gives the jobs nothing that npm or GitHub would accept for a publish", func() {
			for _, name := range npmInstallJobs {
				Expect(ci.Jobs).To(HaveKey(name))
				Expect(ci.Jobs[name].Permissions).To(BeNil(), "%s keeps the workflow's read-only token", name)
				Expect(ci.Jobs[name].Environment).To(BeNil(), name)
				Expect(jobBody(readRepoText(".github/workflows/ci.yml"), name)).NotTo(MatchRegexp(`\bsecrets\b`), name)
			}
			Expect(readRepoText(".github/workflows/ci.yml")).To(MatchRegexp(`(?m)^permissions:\n  contents: read\n\n`))
		})

		It("proves the publish guards before it packs anything, and lets no failure pass", func() {
			job := ci.Jobs["npm-test-packages"]
			guards := stepRunning(job.Steps, "mise run npm-install-guards-acceptance")
			pack := stepRunning(job.Steps, "mise run npm-test-packages")

			Expect(guards).To(BeNumerically(">=", 0))
			Expect(pack).To(BeNumerically(">", guards))
			job.runs("mise run npm-install-guards-acceptance")
		})

		It("runs the guard specs for real, names each, and fails when none runs", func() {
			body := taskBody(toml, "npm-install-guards-acceptance")

			Expect(body).To(ContainSubstring(`run = "go test -v -count=1 ./internal/npmpackages/installtests -run '^TestNpmInstallTestsAcceptance$' -ginkgo.v -ginkgo.fail-on-empty"`))
			Expect(body).To(ContainSubstring(`COACH_NPM_INSTALL_GUARDS_ACCEPTANCE = "1"`))
		})
	})

	It("never saves a cache, which a release build could restore, from a job that runs the registry's packages", func() {
		for _, name := range npmInstallJobs {
			Expect(stepsUsing(ci.Jobs[name].Steps, "actions/cache")).To(BeEmpty(), "%s may use actions/cache/restore", name)
		}
	})

	When("coach has a build for a platform", func() {
		It("installs that build on a runner of the same platform, with every package manager on Linux x64", func() {
			job := ci.Jobs["npm-install"]
			suites := map[string]string{}
			for _, row := range job.Strategy.Matrix.Include {
				suites[row["target"]] = row["suite"]
			}
			expected := map[string]string{}
			for _, match := range regexp.MustCompile(`\{ os: "(\w+)", cpu: "(\w+)"`).FindAllStringSubmatch(readRepoText("js/coach/scripts/manifests.mjs"), -1) {
				expected[match[1]+"-"+match[2]] = "portable"
			}
			expected["linux-x64"] = "full"

			Expect(suites).To(Equal(expected))
			Expect(job.If).To(BeEmpty())
			Expect(job.RunsOn).To(Equal("${{ matrix.runner }}"))
			install := job.runs("internal/npmpackages/installtests/run.sh ${{ matrix.suite }} dist/npm")
			Expect(install.If).To(BeEmpty())
			platform := job.runs(`test "$(mise exec -- node -p`)
			Expect(platform.Run).To(And(ContainSubstring("process.arch"), HaveSuffix(`= "${{ matrix.target }}"`)),
				"a label that moves to another CPU must fail, not test another build")
		})

		It("sends real console events on Windows, and names each", func() {
			step := ci.Jobs["npm-install"].runs("mise run npm-windows-launcher-acceptance")

			Expect(step.If).To(Equal("${{ !cancelled() && matrix.target == 'win32-x64' }}"))
			body := taskBody(toml, "npm-windows-launcher-acceptance")
			Expect(body).To(ContainSubstring("go test -v "))
			Expect(body).To(ContainSubstring("-ginkgo.v -ginkgo.fail-on-empty"))
		})
	})

	It("installs and scans on Alpine", func() {
		job := ci.Jobs["npm-install-alpine"]

		Expect(jobBody(readRepoText(".github/workflows/ci.yml"), "npm-install-alpine")).
			To(MatchRegexp(`(?m)^    container: node:[0-9.]+-alpine[0-9.]+@sha256:[0-9a-f]{64}$`))
		Expect(job.If).To(BeEmpty())
		install := job.runs("node internal/npmpackages/installtests/run.mjs --packages dist/npm --suite alpine ")
		Expect(install.If).To(BeEmpty())
	})

	It("installs the registry and package managers from the lock file, without install scripts", func() {
		Expect(taskBody(toml, "npm-install-tools")).To(MatchRegexp(`(?m)^run = ".*npm ci --ignore-scripts `))
		ci.Jobs["npm-install-alpine"].runs("npm ci --ignore-scripts ")
	})

	It("lets Renovate move each package manager only inside the major version that its cases name", func() {
		var tools struct{ Dependencies map[string]string }
		Expect(json.Unmarshal([]byte(readRepoText(installTestTools)), &tools)).To(Succeed())
		limits := versionLimitsFor(installTestTools)

		Expect(limits).To(Equal(map[string]string{"npm10": "<11", "npm11": "<12", "npm12": "<13", "yarn1": "<2", "yarn4": "<5"}))
		for name := range limits {
			Expect(tools.Dependencies).To(HaveKey(name))
		}
	})
})
