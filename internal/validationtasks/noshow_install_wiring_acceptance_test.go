package validationtasks

import (
	"maps"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	noshowInstallTest = "node internal/npmpackages/installtests/noshow/run.mjs --packages dist/noshow-npm"
	noshowManual      = "noshow-install-desktop.yml"
)

// matrixRunners maps each target of a job's matrix to the runner that it names.
func matrixRunners(job parsedWorkflowJob) map[string]string {
	runners := map[string]string{}
	for _, row := range job.Strategy.Matrix.Include {
		runners[row["target"]] = row["runner"]
	}
	return runners
}

var _ = Describe("noshow-scan npm packages in CI", func() {
	var (
		ci   parsedWorkflow
		toml string
		text string
	)

	BeforeEach(func() {
		ci = workflowNamed("ci.yml").parsed
		toml = readRepoText("mise.toml")
		text = readRepoText(".github/workflows/ci.yml")
	})

	It("are packed on Linux, as a release packs them, under a version no release uses", func() {
		job := ci.Jobs["npm-test-packages"]

		Expect(stepRunning(job.Steps, "mise run noshow-npm-test-packages")).
			To(BeNumerically(">", stepRunning(job.Steps, "mise run npm-test-packages")), "GoReleaser empties dist/")
		Expect(taskBody(toml, "noshow-npm-test-packages")).
			To(And(ContainSubstring("js/noshow-scan/scripts/pack.mjs"), ContainSubstring("v0.0.0-test.g"), ContainSubstring("dist/noshow-npm")))
		Expect(jobBody(text, "npm-test-packages")).To(ContainSubstring("name: noshow-test-packages"))
	})

	It("are installed and scanned on Linux on every pull request", func() {
		job := ci.Jobs["noshow-install"]

		Expect(matrixRunners(job)).To(Equal(map[string]string{"linux-x64": "ubuntu-latest", "linux-arm64": "ubuntu-24.04-arm"}))
		Expect(job.RunsOn).To(Equal("${{ matrix.runner }}"))
		Expect(job.If).To(BeEmpty())
		Expect(job.Permissions).To(BeNil())
		Expect(job.Environment).To(BeNil())
		Expect(jobBody(text, "noshow-install")).NotTo(MatchRegexp(`\bsecrets\b`))
		Expect(jobBody(text, "noshow-install")).To(ContainSubstring(noshowInstallTest))
		Expect(jobBody(text, "noshow-install")).NotTo(ContainSubstring("continue-on-error"))
		Expect(jobBody(text, "noshow-install")).To(ContainSubstring(`= "${{ matrix.target }}"`))
	})

	It("take no Mac or Windows runner from a pull request or the merge queue", func() {
		checked := 0
		for _, name := range leafJobs(text) {
			if !strings.Contains(jobBody(text, name), "noshow-test-packages") {
				continue
			}
			checked++
			labels := []string{ci.Jobs[name].RunsOn}
			if labels[0] == "${{ matrix.runner }}" {
				labels = slices.Collect(maps.Values(matrixRunners(ci.Jobs[name])))
			}
			Expect(labels).To(HaveEach(HavePrefix("ubuntu-")), name)
		}
		Expect(checked).To(Equal(3), "the job that packs them and the two that install them")
	})

	When("a maintainer starts the check of macOS and Windows", func() {
		var (
			manual     parsedWorkflow
			manualText string
		)

		BeforeEach(func() {
			manualText = readRepoText(".github/workflows/" + noshowManual)
			manual = workflowNamed(noshowManual).parsed
		})

		It("runs only when started by hand, with a read-only token and no secrets", func() {
			Expect(manualText).To(MatchRegexp(`(?m)^on:\n  workflow_dispatch:\n\n`))
			Expect(manualText).To(MatchRegexp(`(?m)^permissions:\n  contents: read\n\n`))
			Expect(manualText).NotTo(MatchRegexp(`\bsecrets\b|continue-on-error|environment:|id-token`))
		})

		It("installs and scans on each platform that pull requests leave out", func() {
			Expect(matrixRunners(manual.Jobs["install"])).To(Equal(map[string]string{
				"darwin-arm64": "macos-latest", "darwin-x64": "macos-15-intel",
				"win32-x64": "windows-latest", "win32-arm64": "windows-11-arm",
			}))
			Expect(manual.Jobs["pack"].RunsOn).To(Equal("ubuntu-latest"))
			Expect(stepRunning(manual.Jobs["pack"].Steps, "mise run noshow-npm-test-packages")).To(BeNumerically(">=", 0))
			Expect(jobBody(manualText, "install")).To(ContainSubstring(noshowInstallTest))
			Expect(jobBody(manualText, "install")).To(ContainSubstring(`= "${{ matrix.target }}"`))
		})

		It("puts Socket Firewall in front of its npm install", func() {
			job := manual.Jobs["install"]
			firewall := slices.IndexFunc(job.Steps, func(step parsedWorkflowStep) bool { return strings.HasPrefix(step.Uses, socketAction+"@") })

			Expect(job.Env).To(HaveKeyWithValue(npmFirewallSwitch, "1"))
			Expect(firewall).To(And(BeNumerically(">=", 0), BeNumerically("<", stepRunning(job.Steps, "mise run npm-install-tools"))))
		})
	})

	It("are installed and scanned on musl Linux, x64 and arm64", func() {
		Expect(jobBody(text, "npm-install-alpine")).To(ContainSubstring(noshowInstallTest))
		Expect(jobBody(text, "noshow-install")).
			To(And(ContainSubstring("if: matrix.target == 'linux-arm64'"), ContainSubstring("-alpine"), ContainSubstring("docker run")))
	})

	It("cannot merge when one of those installs fails", func() {
		Expect(needsList(jobBody(text, "status"))).To(ContainElement("noshow-install"))
	})

	It("compiles the command for Windows", func() {
		Expect(taskBody(toml, "noshow-windows-vet")).To(ContainSubstring("./cmd/noshow-scan/..."))
	})
})
