package validationtasks

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const noshowInstallTest = "node internal/npmpackages/installtests/noshow/run.mjs --packages dist/noshow-npm"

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

	It("are installed and scanned on a runner of each platform", func() {
		job := ci.Jobs["noshow-install"]
		runners := map[string]string{}
		for _, row := range job.Strategy.Matrix.Include {
			runners[row["target"]] = row["runner"]
		}

		Expect(runners).To(Equal(map[string]string{
			"linux-x64": "ubuntu-latest", "linux-arm64": "ubuntu-24.04-arm",
			"darwin-arm64": "macos-latest", "darwin-x64": "macos-15-intel",
			"win32-x64": "windows-latest", "win32-arm64": "windows-11-arm",
		}))
		Expect(job.If).To(BeEmpty())
		Expect(job.Permissions).To(BeNil())
		Expect(job.Environment).To(BeNil())
		Expect(jobBody(text, "noshow-install")).NotTo(MatchRegexp(`\bsecrets\b`))
		Expect(jobBody(text, "noshow-install")).To(ContainSubstring(noshowInstallTest))
		Expect(jobBody(text, "noshow-install")).NotTo(ContainSubstring("continue-on-error"))
		Expect(jobBody(text, "noshow-install")).To(ContainSubstring(`= "${{ matrix.target }}"`))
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
