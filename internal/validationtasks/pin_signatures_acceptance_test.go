package validationtasks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const pinsDirectory = "internal/codesignalcli/tstoolchain/verifiedcompiler/pins"

// platformsCoachShips are the platforms of the release archives, as npm names them.
var platformsCoachShips = []string{"--os=darwin --cpu=arm64", "--os=darwin --cpu=x64", "--os=linux --cpu=arm64", "--os=linux --cpu=x64", "--os=win32 --cpu=x64"}

// runPinSignatures runs the real task from mise.toml over two pins, with a stand-in npm that logs each call with the
// version its directory pins, and fails the signature audit when auditStatus is not 0.
func runPinSignatures(auditStatus string) (calls []string, err error) {
	GinkgoHelper()
	requireMise()
	project, bin, log := GinkgoT().TempDir(), GinkgoT().TempDir(), filepath.Join(GinkgoT().TempDir(), "calls")
	Expect(os.WriteFile(filepath.Join(project, "mise.toml"),
		[]byte("[tasks.pins-signatures]"+taskBody(readRepoText("mise.toml"), "pins-signatures")), 0o600)).To(Succeed())
	for _, version := range []string{"1.0.0", "2.0.0"} {
		pin := filepath.Join(project, pinsDirectory, version)
		Expect(os.MkdirAll(pin, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(pin, "package.json"), []byte(version), 0o600)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(pin, "package-lock.json"), []byte("{}"), 0o600)).To(Succeed())
	}
	script := "#!/bin/sh\necho \"$(cat package.json) $*\" >> '" + log + "'\nif [ \"$1\" = audit ]; then exit " + auditStatus + "; fi\n"
	Expect(os.WriteFile(filepath.Join(bin, "npm"), []byte(script), 0o755)).To(Succeed()) //nolint:gosec // must run

	command := exec.Command("mise", "run", "--quiet", "pins-signatures")
	command.Dir = project
	command.Env = append(withoutNpmFirewallSwitch(os.Environ()),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"MISE_CONFIG_DIR="+GinkgoT().TempDir(), "MISE_TRUSTED_CONFIG_PATHS="+project)
	err = command.Run()
	recorded, readErr := os.ReadFile(log)
	Expect(readErr).NotTo(HaveOccurred())
	return strings.Split(strings.TrimSpace(string(recorded)), "\n"), err
}

var _ = Describe("the registry signatures of the TypeScript lockfiles coach ships", func() {
	It("checks every pinned version, installed for every platform coach ships", func() {
		calls, err := runPinSignatures("0")

		Expect(err).NotTo(HaveOccurred())
		var expected []string
		for _, version := range []string{"1.0.0", "2.0.0"} {
			for _, platform := range platformsCoachShips {
				expected = append(expected, version+" ci --ignore-scripts --no-audit --no-fund "+platform, version+" audit signatures")
			}
		}
		Expect(calls).To(Equal(expected))
	})

	It("fails when a signature does not check out", func() {
		calls, err := runPinSignatures("1")

		Expect(err).To(HaveOccurred())
		Expect(calls).To(HaveLen(2))
	})

	It("is a step of CI that no condition can skip", func() {
		ci, err := unmarshalWorkflow([]byte(readRepoText(".github/workflows/ci.yml")))
		Expect(err).NotTo(HaveOccurred())

		Expect(ci.Jobs["js-verify"].commands()).To(ContainElement("mise run pins-signatures"))
	})
})
