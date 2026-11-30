package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The shapes of GitHub issue #1047: a Go root that holds Go source but no module, because the module's go.mod sits above it.
// The verdict, the code and the exit status are the documented ones (docs/cli-codesignal.md, layer_membership: "Go: no module
// sits at or under the root, for example roots: ["pkg"] with go.mod at the repository root"); the message is what the issue is about.
const (
	moduleAbovePolicy = `{"schema_version":"1","roots":["pkg"],"layers":[{"name":"alpha","prefixes":["pkg/a"]},{"name":"beta","prefixes":["pkg/b"]}],"forbidden_imports":[{"from":"beta","to":"alpha"}]}`
	nestedAbovePolicy = `{"schema_version":"1","roots":["svc/pkg"],"layers":[{"name":"alpha","prefixes":["svc/pkg/a"]},{"name":"beta","prefixes":["svc/pkg/b"]}],"forbidden_imports":[{"from":"beta","to":"alpha"}]}`

	// What the issue says is wrong: the roots do hold Go source.
	issue1047Denial = "hold no Go source"
)

var _ = Describe("A Go root that holds Go source but no module says so truthfully (GitHub issue #1047)", func() {
	scan := func(repo string) (string, int) {
		stdout, _, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")
		return string(stdout), exitCode
	}

	messageOf := func(stdout string) string {
		GinkgoHelper()
		report := decodeCoachReport([]byte(stdout))
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		diagnostic, named := rootsEmptyDiagnostic(report.ProjectCoverage)
		Expect(named).To(BeTrue(), "coverage diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		return diagnostic.Message
	}

	When("go.mod is at the repository root and the roots are [\"pkg\"], which hold Go source", func() {
		var repo string

		BeforeEach(func() {
			repo = newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "pkg/a/a.go", "package a\n\nimport _ \"example.com/app/pkg/b\"\n")
			commitFile(repo, "pkg/b/b.go", "package b\n")
			commitFile(repo, "project.json", moduleAbovePolicy)
		})

		It("names the roots, says no module sits at or under them, names the go.mod above and says a root inside that module is not read", func() {
			stdout, _ := scan(repo)

			message := messageOf(stdout)
			Expect(message).To(ContainSubstring("[pkg]"))
			Expect(message).To(ContainSubstring("no go.mod sits at or under them"))
			Expect(message).To(ContainSubstring("a go.mod sits above them (go.mod)"))
			Expect(message).To(ContainSubstring("a root inside that module is not read"))
			Expect(message).To(ContainSubstring("Coach reads a Go root only when a module sits at or under it"))
			Expect(message).NotTo(ContainSubstring("under a module"), "pkg sits under the module at the repository root and is still refused")
			Expect(message).NotTo(ContainSubstring(issue1047Denial))
		})

		It("is still incomplete, with the same counts and exit status, as it was", func() {
			stdout, exitCode := scan(repo)

			report := decodeCoachReport([]byte(stdout))
			Expect(report.ProjectCoverage.Complete).To(BeFalse())
			Expect(report.ProjectCoverage.Counts["roots_seen"]).To(BeZero())
			Expect(report.ProjectCoverage.Counts["files_seen"]).To(BeZero())
			Expect(exitCode).To(Equal(3))
		})
	})

	When("the go.mod above the roots is in a directory that is not the repository root", func() {
		It("names that go.mod by its path", func() {
			repo := newTempGitRepo()
			commitFile(repo, "svc/go.mod", "module example.com/svc\n\ngo 1.25\n")
			commitFile(repo, "svc/pkg/a/a.go", "package a\n\nimport _ \"example.com/svc/pkg/b\"\n")
			commitFile(repo, "svc/pkg/b/b.go", "package b\n")
			commitFile(repo, "project.json", nestedAbovePolicy)

			stdout, _ := scan(repo)

			message := messageOf(stdout)
			Expect(message).To(ContainSubstring("a go.mod sits above them (svc/go.mod)"))
			Expect(message).NotTo(ContainSubstring(issue1047Denial))
		})
	})

	When("go.mod files sit above the roots at more than one level", func() {
		It("names each of them, nearest the roots first", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "svc/go.mod", "module example.com/svc\n\ngo 1.25\n")
			commitFile(repo, "svc/pkg/a/a.go", "package a\n\nimport _ \"example.com/svc/pkg/b\"\n")
			commitFile(repo, "svc/pkg/b/b.go", "package b\n")
			commitFile(repo, "project.json", nestedAbovePolicy)

			stdout, _ := scan(repo)

			Expect(messageOf(stdout)).To(ContainSubstring("go.mod files sit above them (svc/go.mod, go.mod)"))
		})
	})

	When("no go.mod exists at, under or above the roots", func() {
		It("says no module sits at or under them and names no go.mod above", func() {
			repo := newTempGitRepo()
			commitFile(repo, "pkg/a/a.go", "package a\n")
			commitFile(repo, "pkg/b/b.go", "package b\n")
			commitFile(repo, "project.json", moduleAbovePolicy)

			stdout, _ := scan(repo)

			message := messageOf(stdout)
			Expect(message).To(ContainSubstring("no go.mod sits at or under them"))
			Expect(message).NotTo(ContainSubstring("sits above them"))
			Expect(message).NotTo(ContainSubstring("sit above them"))
			Expect(message).NotTo(ContainSubstring(issue1047Denial))
		})
	})

	When("the roots hold a module that has no Go file", func() {
		It("keeps saying the roots hold no Go source, which is true there", func() {
			repo := newTempGitRepo()
			commitFile(repo, "pkg/go.mod", goModuleFile)
			commitFile(repo, "pkg/README.md", "docs only\n")
			commitFile(repo, "project.json", moduleAbovePolicy)

			stdout, _ := scan(repo)

			message := messageOf(stdout)
			Expect(message).To(ContainSubstring("hold no Go source"))
			Expect(message).To(ContainSubstring("roots_seen=1"))
		})
	})

	When("the module is at the root and the policy's root is that module", func() {
		It("is complete with no cause (control)", func() {
			repo := newTempGitRepo()
			commitFile(repo, "pkg/go.mod", goModuleFile)
			commitFile(repo, "pkg/a/a.go", "package a\n\nimport _ \"example.com/app/b\"\n")
			commitFile(repo, "pkg/b/b.go", "package b\n")
			commitFile(repo, "project.json", moduleAbovePolicy)

			stdout, exitCode := scan(repo)

			report := decodeCoachReport([]byte(stdout))
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
			_, named := rootsEmptyDiagnostic(report.ProjectCoverage)
			Expect(named).To(BeFalse())
			Expect(exitCode).To(Equal(0))
		})
	})
})
