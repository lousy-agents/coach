package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The exact words of project_roots_empty for a Go root with no module at or under it (GitHub issue #1050, which follows #1047).
// The rows assert the whole message, so deleting a clause, appending text or changing one word fails a row: the substring
// rows of project_go_roots_empty_module_acceptance_test.go cannot see those.
var _ = Describe("The words of project_roots_empty for a Go root with no module at or under it (GitHub issue #1050)", func() {
	const (
		closing = "roots_seen=0, files_seen=0; the Go project analysis saw nothing"
		reading = "Coach reads a Go root only when a module sits at or under it"
	)

	messageFor := func(repo string) string {
		GinkgoHelper()
		stdout, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		diagnostic, named := rootsEmptyDiagnostic(report.ProjectCoverage)
		Expect(named).To(BeTrue(), "coverage diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		return diagnostic.Message
	}

	It("says, with no go.mod anywhere, only that none sits at or under the roots", func() {
		repo := newTempGitRepo()
		commitFile(repo, "pkg/a/a.go", "package a\n")
		commitFile(repo, "pkg/b/b.go", "package b\n")
		commitFile(repo, "project.json", moduleAbovePolicy)

		Expect(messageFor(repo)).To(Equal("the policy's roots [pkg] hold no Go module: no go.mod sits at or under them; " + closing))
	})

	It("says, with one go.mod above the roots, that a root inside that module is not read, and gives the remedy", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/a/a.go", "package a\n\nimport _ \"example.com/app/pkg/b\"\n")
		commitFile(repo, "pkg/b/b.go", "package b\n")
		commitFile(repo, "project.json", moduleAbovePolicy)

		Expect(messageFor(repo)).To(Equal("the policy's roots [pkg] hold no Go module: no go.mod sits at or under them, and a go.mod sits above them (go.mod): " +
			"a root inside that module is not read: " + reading + ", so name the module's directory as the root in the policy; adding a go.mod at or under [pkg] changes the Go build, because go.mod is the Go build's file; " + closing))
	})

	It("says, with more than one go.mod above the roots, that a root inside those modules is not read, and gives the remedy", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "svc/go.mod", "module example.com/svc\n\ngo 1.25\n")
		commitFile(repo, "svc/pkg/a/a.go", "package a\n\nimport _ \"example.com/svc/pkg/b\"\n")
		commitFile(repo, "svc/pkg/b/b.go", "package b\n")
		commitFile(repo, "project.json", nestedAbovePolicy)

		Expect(messageFor(repo)).To(Equal("the policy's roots [svc/pkg] hold no Go module: no go.mod sits at or under them, and go.mod files sit above them (svc/go.mod, go.mod): " +
			"a root inside those modules is not read: " + reading + ", so name a module's directory as the root in the policy; adding a go.mod at or under [svc/pkg] changes the Go build, because go.mod is the Go build's file; " + closing))
	})
})
