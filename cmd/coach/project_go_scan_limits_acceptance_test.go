package main

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// goFileLimit and goManifestLimit are the production limits of a Go project scan; the built binary cannot be given
// smaller ones.
const (
	goFileLimit     = 20000
	goManifestLimit = 5000
)

const noNarrowingHelps = "No setting or command raises this limit, and file-local results are not affected."

func numberedFiles(count int, name func(int) string, content string) map[string]string {
	files := make(map[string]string, count)
	for i := range count {
		files[name(i)] = content
	}
	return files
}

func goFilesUnder(dir string, count int) map[string]string {
	return numberedFiles(count, func(i int) string { return fmt.Sprintf("%s/junk/f%05d.go", dir, i) }, "package junk\n")
}

func twoModuleRepo(roots string) string {
	repo := newTempGitRepo()
	commitFile(repo, "big/go.mod", "module example.com/big\n\ngo 1.25\n")
	commitFile(repo, "small/go.mod", "module example.com/small\n\ngo 1.25\n")
	commitFile(repo, "small/db/db.go", dbPackageFile)
	commitFile(repo, "project.json", `{"schema_version":"1","roots":`+roots+`,"layers":[{"name":"db","prefixes":["small/db"]}],"forbidden_imports":[]}`)
	commitFiles(repo, goFilesUnder("big", goFileLimit+1))
	return repo
}

func scanProject(repo string, extraArgs ...string) (stdout string, exitCode int) {
	args := append([]string{"--project-config", "project.json", "--fail-on-incomplete-coverage"}, extraArgs...)
	out, stderr, code := runCoachCodesignalBaselineRaw(repo, args...)
	Expect(code).To(BeElementOf(0, 3), "stderr: %s", stderr)
	return string(out), code
}

func coverageMessages(stdout string) map[string]string {
	report := decodeCoachReport([]byte(stdout))
	Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
	messages := map[string]string{}
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		messages[diagnostic.Code] = diagnostic.Message
	}
	return messages
}

var _ = Describe("the limits of a Go project scan (#1498)", func() {
	When("the repository holds more than 5,000 files that are neither Go source nor manifests", func() {
		It("reads the project complete (SCAN-2)", func() {
			repo := goLayeredRepo()
			commitFiles(repo, numberedFiles(goManifestLimit+1, func(i int) string { return fmt.Sprintf("data/f%05d.txt", i) }, ""))

			stdout, exitCode := scanProject(repo, "--format=json")

			Expect(coverageMessages(stdout)).NotTo(HaveKey("project_root_incomplete"))
			Expect(decodeCoachReport([]byte(stdout)).ProjectCoverage.Complete).To(BeTrue(), "stdout: %.600s", stdout)
			Expect(exitCode).To(Equal(0))
		})
	})

	When("the repository holds 5,001 go.mod files", Ordered, func() {
		var repo string

		BeforeAll(func() {
			repo = goLayeredRepo()
			commitFiles(repo, numberedFiles(goManifestLimit, func(i int) string { return fmt.Sprintf("m/%05d/go.mod", i) }, "module example.com/m\n\ngo 1.25\n"))
		})

		It("reads incomplete and names the manifest limit, its value and that nothing clears it, in JSON (SCAN-2, SCAN-4)", func() {
			stdout, exitCode := scanProject(repo, "--format=json")

			message := coverageMessages(stdout)["project_root_incomplete"]
			Expect(message).To(ContainSubstring("more than 5,000 go.mod and go.work files"))
			Expect(message).To(ContainSubstring(noNarrowingHelps))
			Expect(message).NotTo(ContainSubstring("narrow"))
			Expect(exitCode).To(Equal(3))
		})

		It("says the same on the first screen of the text report (SCAN-4)", func() {
			stdout, _ := scanProject(repo)

			Expect(stdout).To(MatchRegexp(`(?m)^ +cause: project_root_incomplete: .*more than 5,000 go\.mod and go\.work files`))
		})
	})

	When("one module holds more Go files than the limit", Ordered, func() {
		var repo string

		BeforeAll(func() {
			repo = goLayeredRepo()
			commitFiles(repo, goFilesUnder(".", goFileLimit))
		})

		It("names the Go file limit, its value, the count, and offers no narrowing (SCAN-4)", func() {
			stdout, exitCode := scanProject(repo, "--format=json")

			message := coverageMessages(stdout)["project_file_budget_exceeded"]
			Expect(message).To(ContainSubstring("20,002 Go source files"))
			Expect(message).To(ContainSubstring("at most 20,000"))
			Expect(message).To(ContainSubstring(noNarrowingHelps))
			Expect(message).NotTo(ContainSubstring("narrow"))
			Expect(exitCode).To(Equal(3))
		})

		It("says the same on the first screen of the text report (SCAN-4)", func() {
			stdout, _ := scanProject(repo)

			Expect(stdout).To(MatchRegexp(`(?m)^ +cause: project_file_budget_exceeded: .*20,002 Go source files.*at most 20,000`))
		})
	})

	When("leaving a module out of the roots would fit under the Go file limit", Ordered, func() {
		It("names a module that fits and says the others are not analysed (SCAN-4)", func() {
			stdout, _ := scanProject(twoModuleRepo(`["."]`), "--format=json")

			message := coverageMessages(stdout)["project_file_budget_exceeded"]
			Expect(message).To(ContainSubstring(`narrow the policy's roots, for example to "small"`))
			Expect(message).To(ContainSubstring("modules outside the roots are not analysed"))
		})

		It("reads complete once the advice is followed (SCAN-4)", func() {
			stdout, exitCode := scanProject(twoModuleRepo(`["small"]`), "--format=json")

			Expect(decodeCoachReport([]byte(stdout)).ProjectCoverage.Complete).To(BeTrue(), "stdout: %.600s", stdout)
			Expect(exitCode).To(Equal(0))
		})
	})
})

var _ = Describe("narrowing advice under a policy with required_layer (#1498)", func() {
	// A root that fits can still read incomplete under required_layer, when it leaves out the layer or every route
	// handler, so no root is offered.
	It("offers no narrowing, although a module would fit under the Go file limit (SCAN-4)", func() {
		repo := twoModuleRepo(`["."]`)
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."],"layers":[{"name":"db","prefixes":["small/db"]}],"forbidden_imports":[],"required_layer":"db"}`)

		stdout, _ := scanProject(repo, "--format=json")

		message := coverageMessages(stdout)["project_file_budget_exceeded"]
		Expect(message).To(ContainSubstring(noNarrowingHelps))
		Expect(message).NotTo(ContainSubstring("narrow"))
	})
})
