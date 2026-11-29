package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type releaseSmokeCounts struct {
	BaselineSignals   int `json:"baseline_signals"`
	FilesUnanalyzed   int `json:"files_unanalyzed"`
	IntroducedSignals int `json:"introduced_signals"`
	ExistingSignals   int `json:"existing_signals"`
	ResolvedSignals   int `json:"resolved_signals"`
	UnknownSignals    int `json:"unknown_signals"`
}

type releaseSmokeExpectations struct {
	Tree     string             `json:"tree"`
	Baseline releaseSmokeCounts `json:"baseline"`
	Diff     releaseSmokeCounts `json:"diff"`
}

func releaseSmokeSummary(stdout []byte) releaseSmokeCounts {
	GinkgoHelper()
	var report struct {
		Summary releaseSmokeCounts `json:"summary"`
	}
	Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)
	return report.Summary
}

// The release smoke (#276) scans a fixture repository with the packaged binary and compares what it reports with
// testdata/release-smoke/expected.json. These specs hold the fixture, the expectations and the analyzer together on
// every pull request, so a change in what coach reports fails here and not on a release.
var _ = Describe("the committed release smoke fixture and its expectations match what coach reports (#276)", func() {
	var repository, firstCommit string
	var expected releaseSmokeExpectations

	BeforeEach(func() {
		root := repositoryRoot()
		raw, err := os.ReadFile(filepath.Join(root, "testdata", "release-smoke", "expected.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(json.Unmarshal(raw, &expected)).To(Succeed())

		repository = filepath.Join(GinkgoT().TempDir(), "fixture")
		output, err := exec.Command(filepath.Join(root, ".github", "scripts", "build-smoke-fixture.sh"), filepath.Join(root, "testdata", "release-smoke"), repository).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "building the fixture: %s", output)
		firstCommit = strings.TrimSpace(runGitInRepo(repository, "rev-list", "--max-parents=0", "HEAD"))
	})

	It("has the tree the expectations name", func() {
		Expect(runGitInRepo(repository, "rev-parse", "HEAD^{tree}")).To(Equal(expected.Tree))
	})

	It("reports the baseline counts the expectations name, with a baseline signal and every file analyzed", func() {
		stdout, stderr, exitCode := runCoachBinary(commandPath, repository, nil, "codesignal", "--baseline", "--format", "json")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

		got := releaseSmokeSummary(stdout)

		Expect(expected.Baseline.BaselineSignals).To(BeNumerically(">", 0))
		Expect(got.BaselineSignals).To(Equal(expected.Baseline.BaselineSignals))
		Expect(got.FilesUnanalyzed).To(Equal(expected.Baseline.FilesUnanalyzed))
	})

	It("reports the lifecycle counts the expectations name from the first commit to the second", func() {
		stdout, stderr, exitCode := runCoachBinary(commandPath, repository, nil, "codesignal", "--base", firstCommit, "--format", "json")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

		got := releaseSmokeSummary(stdout)

		Expect(expected.Diff.IntroducedSignals).To(BeNumerically(">", 0))
		Expect(got.IntroducedSignals).To(Equal(expected.Diff.IntroducedSignals))
		Expect(got.ExistingSignals).To(Equal(expected.Diff.ExistingSignals))
		Expect(got.ResolvedSignals).To(Equal(expected.Diff.ResolvedSignals))
		Expect(got.UnknownSignals).To(Equal(expected.Diff.UnknownSignals))
	})
})
