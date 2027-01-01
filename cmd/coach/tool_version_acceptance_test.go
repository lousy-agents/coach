package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal tool version", func() {
	When("the binary was built without a release version", func() {
		It("records dev in scope.tool_version of the JSON report", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

			Expect(toolVersionOf(stdout)).To(Equal("dev"))
		})

		It("opens the text report with a coach dev line for --baseline and for --base", func() {
			repo := newTempGitRepo()
			base := commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")
			commitFile(repo, "b.go", "package a\n\nfunc B() {}\n")

			baselineOut, baselineErr, baselineExit := runCoachCodesignalBaselineRaw(repo)
			Expect(baselineExit).To(Equal(0), "stderr: %s", baselineErr)
			Expect(strings.Split(string(baselineOut), "\n")[0]).To(Equal("coach dev"))

			diffOut, diffErr, diffExit := runCoachCodesignalRaw(repo, base)
			Expect(diffExit).To(Equal(0), "stderr: %s", diffErr)
			Expect(strings.Split(string(diffOut), "\n")[0]).To(Equal("coach dev"))
		})
	})

	When("the binary was built with a release version", func() {
		const release = "v9.9.9-test"

		It("reports that version from --version, the JSON scope and the text header, with and without a project config", func() {
			binary := buildCoachWithVersion(release)
			repo := newTempGitRepo()
			commitLayerViolation(repo)

			versionOut, _, versionExit := runCoachBinary(binary, repo, nil, "--version")
			Expect(versionExit).To(Equal(0))
			Expect(strings.TrimSpace(string(versionOut))).To(Equal(release))

			plainJSON, plainErr, plainExit := runCoachBinary(binary, repo, nil, "codesignal", "--baseline", "--format=json", "--no-interactive")
			Expect(plainExit).To(BeElementOf(0, 3), "stderr: %s", plainErr)
			Expect(toolVersionOf(plainJSON)).To(Equal(release))

			configuredJSON, configuredErr, configuredExit := runCoachBinary(binary, repo, nil, "codesignal", "--baseline", "--format=json", "--no-interactive", "--project-config", ".lousy-agents/coach.json")
			Expect(configuredExit).To(BeElementOf(0, 3), "stderr: %s", configuredErr)
			Expect(toolVersionOf(configuredJSON)).To(Equal(release))

			textOut, textErr, textExit := runCoachBinary(binary, repo, nil, "codesignal", "--baseline", "--no-interactive")
			Expect(textExit).To(BeElementOf(0, 3), "stderr: %s", textErr)
			Expect(strings.Split(string(textOut), "\n")[0]).To(Equal("coach " + release))
		})
	})

	When("the binary was built with an empty version", func() {
		It("writes unknown to scope.tool_version so the key never vanishes", func() {
			binary := buildCoachWithVersion("")
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")

			stdout, stderr, exitCode := runCoachBinary(binary, repo, nil, "codesignal", "--baseline", "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(toolVersionOf(stdout)).To(Equal("unknown"))
		})
	})
})

func toolVersionOf(stdout []byte) string {
	var raw struct {
		Scope struct {
			ToolVersion *string `json:"tool_version"`
		} `json:"scope"`
	}
	ExpectWithOffset(1, json.Unmarshal(stdout, &raw)).To(Succeed(), "stdout: %s", stdout)
	ExpectWithOffset(1, raw.Scope.ToolVersion).NotTo(BeNil(), "scope.tool_version is absent: %s", stdout)
	return *raw.Scope.ToolVersion
}

func buildCoachWithVersion(version string) string {
	directory, err := os.MkdirTemp("", "coach-version-build-*")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(os.RemoveAll, directory)

	binary := filepath.Join(directory, "coach")
	build := exec.Command("go", "build", "-ldflags", "-X main.version="+version, "-o", binary, ".")
	build.Dir = filepath.Join(repositoryRoot(), "cmd", "coach")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	output, err := build.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "building coach: %s", output)
	return binary
}

// belowVersionHeader drops the leading "coach <version>" line so specs that pin the report's own opening lines
// do not each restate it.
func belowVersionHeader(stdout []byte) []byte {
	Expect(string(stdout)).To(HavePrefix("coach "))
	_, rest, found := bytes.Cut(stdout, []byte("\n"))
	Expect(found).To(BeTrue(), "stdout: %s", stdout)
	return rest
}
