package validationtasks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Go version verifier script", func() {
	var scriptPath string

	BeforeEach(func() {
		var err error
		scriptPath, err = filepath.Abs(filepath.Join("..", "..", ".github", "scripts", "verify-go-version.sh"))
		Expect(err).NotTo(HaveOccurred())

		if _, err := exec.LookPath("mise"); err != nil {
			if os.Getenv("COACH_REQUIRE_REAL_MISE") != "" {
				Fail(fmt.Sprintf("mise is required on PATH here: %v", err))
			}
			Skip(fmt.Sprintf("mise is not on PATH: %v", err))
		}
	})

	When("comparing mise.toml tools.go against go on PATH", func() {
		It("succeeds when go on PATH matches a double-quoted tools.go pin", func() {
			out, err := runVerifierWithFixture(scriptPath, "[tools]\ngo = \"1.27.4\"\n", "1.27.4")
			Expect(err).NotTo(HaveOccurred(), "verifier output:\n%s", out)
			Expect(out).To(ContainSubstring("go1.27.4"))
		})

		It("preserves the result with equivalent single-quoted TOML formatting", func() {
			out, err := runVerifierWithFixture(scriptPath, "[tools]\ngo = '1.27.4'\n", "1.27.4")
			Expect(err).NotTo(HaveOccurred(), "verifier output:\n%s", out)
			Expect(out).To(ContainSubstring("go1.27.4"))
		})

		It("fails with expected and actual versions when go on PATH mismatches tools.go", func() {
			out, err := runVerifierWithFixture(scriptPath, "[tools]\ngo = \"1.27.4\"\n", "1.26.0")
			Expect(err).To(HaveOccurred())
			Expect(out).To(ContainSubstring("go1.27.4"))
			Expect(out).To(ContainSubstring("go1.26.0"))
		})
	})
})

func runVerifierWithFixture(scriptPath, miseTomlContent, fakeGoVersion string) (string, error) {
	workDir := GinkgoT().TempDir()
	binDir := filepath.Join(workDir, "bin")
	Expect(os.MkdirAll(binDir, 0o755)).To(Succeed())

	fakeGoPath := filepath.Join(binDir, "go")
	fakeGoScript := fmt.Sprintf("#!/usr/bin/env sh\necho \"go version go%s linux/amd64\"\n", fakeGoVersion)
	Expect(os.WriteFile(fakeGoPath, []byte(fakeGoScript), 0o755)).To(Succeed())

	miseTomlPath := filepath.Join(workDir, "mise.toml")
	Expect(os.WriteFile(miseTomlPath, []byte(miseTomlContent), 0o644)).To(Succeed())

	cmd := exec.Command(scriptPath)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	return string(out), err
}
