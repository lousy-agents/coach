package main

import (
	"encoding/json"
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type reportedCoverage struct {
	Phase       string `json:"phase"`
	Complete    bool   `json:"complete"`
	Diagnostics []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Path    string `json:"path"`
	} `json:"diagnostics"`
}

func (c reportedCoverage) messages() string {
	var all []string
	for _, diagnostic := range c.Diagnostics {
		all = append(all, diagnostic.Message)
	}
	return strings.Join(all, "\n")
}

// reportedCoverages reads the head's and the base's project coverage from a JSON report; the base's is nil when the
// report has none.
func reportedCoverages(stdout []byte) (head reportedCoverage, base *reportedCoverage, keys map[string]json.RawMessage) {
	GinkgoHelper()
	Expect(json.Unmarshal(stdout, &keys)).To(Succeed(), "stdout: %s", stdout)
	Expect(json.Unmarshal(keys["project_coverage"], &head)).To(Succeed())
	if raw, present := keys["base_project_coverage"]; present {
		base = &reportedCoverage{}
		Expect(json.Unmarshal(raw, base)).To(Succeed())
	}
	return head, base, keys
}

var _ = Describe("coach codesignal carries the base side's project coverage cause (#962)", func() {
	const brokenService = "package service\n\nfunc S() {\n\tundefinedThing()\n}\n"

	It("carries the base's diagnostics apart from the head's when only the base is incomplete", func() {
		lab := healthyFirstScreenLab()
		lab.baseGoMod = goModNewerThanInstalled
		scanned := lab.scanIn(true, os.Environ(), "--format=json")

		head, base, _ := reportedCoverages(scanned.stdout)

		Expect(base).NotTo(BeNil(), "the report has no base_project_coverage")
		Expect(base.Complete).To(BeFalse())
		Expect(base.Diagnostics).NotTo(BeEmpty())
		Expect(base.Diagnostics[0].Code).To(Equal("project_callgraph_build_failed"))
		Expect(base.messages()).To(ContainSubstring("go.mod requires Go 1.99 or later"))
		Expect(head.Complete).To(BeTrue())
		Expect(head.messages()).NotTo(ContainSubstring("go.mod requires"), "a base-side diagnostic is never a head-side one")
	})

	When("both sides are incomplete, for different reasons", func() {
		// The base's go.mod needs a newer Go than is installed; the head fixes that and adds a package that does not build.
		scan := func(extra ...string) []byte {
			GinkgoHelper()
			repo := newTempGitRepo()
			lab := healthyFirstScreenLab()
			files := lab.files
			files["go.mod"] = goModNewerThanInstalled
			commitFiles(repo, files)
			base := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "pkg/service/s.go", brokenService)
			args := append([]string{"codesignal", "--base", base, "--project-language", "go"}, extra...)
			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(), args...)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			return stdout
		}

		It("keeps each side's cause out of the other side's coverage in the JSON report", func() {
			head, base, _ := reportedCoverages(scan("--format=json"))

			Expect(base).NotTo(BeNil())
			Expect(base.messages()).To(ContainSubstring("go.mod requires Go 1.99 or later"))
			Expect(base.messages()).NotTo(ContainSubstring("undefinedThing"), "the head's failure is not the base's")
			Expect(head.Complete).To(BeFalse())
			Expect(head.messages()).To(ContainSubstring("undefinedThing"))
			Expect(head.messages()).NotTo(ContainSubstring("go.mod requires"), "the base's failure is not the head's")
		})

		It("names each side's cause under its own line on the first screen, and never the other side's", func() {
			block := coverageBlock(string(scan()))
			head, base, found := strings.Cut(block, "  base ")

			Expect(found).To(BeTrue(), "block: %s", block)
			Expect(head).To(ContainSubstring("undefinedThing"))
			Expect(head).NotTo(ContainSubstring("go.mod requires"))
			Expect(base).To(ContainSubstring("go.mod requires Go 1.99 or later"))
			Expect(base).NotTo(ContainSubstring("undefinedThing"))
			Expect(base).NotTo(ContainSubstring("to see why"))
		})
	})

	// Pins: each holds before the field exists and must keep holding. The field is absent when no base side was
	// analyzed, and when its coverage is complete.
	It("has no base_project_coverage in a baseline scan", func() {
		stdout, _ := healthyFirstScreenLab().scan(false, onlyGitOnPath(), "--format=json")

		_, base, _ := reportedCoverages(stdout)

		Expect(base).To(BeNil())
	})

	It("has no base_project_coverage when the base's coverage is complete, whatever the head's is", func() {
		stdout, _ := healthyFirstScreenLab().scan(true, os.Environ(), "--format=json")

		head, base, _ := reportedCoverages(stdout)

		Expect(head.Complete).To(BeTrue())
		Expect(base).To(BeNil())
	})

	It("has no base_project_coverage when only the head is incomplete", func() {
		lab := healthyFirstScreenLab()
		lab.goMod = goModNewerThanInstalled
		scanned := lab.scanIn(true, os.Environ(), "--format=json")

		head, base, _ := reportedCoverages(scanned.stdout)

		Expect(head.Complete).To(BeFalse())
		Expect(base).To(BeNil())
	})
})
