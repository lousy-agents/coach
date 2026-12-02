package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func goProjectDiagnosticMessage(stdout []byte, code string) string {
	report := decodeCoachReport(stdout)
	Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == code {
			return diagnostic.Message
		}
	}
	return ""
}

var _ = Describe("a go.work's use entries draw project_root_ambiguous only for a nested go.work, and name that go.work's path (#1169)", func() {
	It("draws no ambiguity for a go.work whose only use entry is its own directory, and the scan reads complete", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a.go", "package app\n\nfunc A() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse .\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		report := scanGoBaseline(repo)
		Expect(coverageDiagnosticCodes(runGoScanJSON(repo))).NotTo(ContainElement("project_root_ambiguous"), "use . names the workspace's own directory, which is not ambiguous")
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "a self-use leaves the scan complete")
	})

	It("draws no ambiguity for a go.work that uses its own directory and a sibling module, and the scan reads complete", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a.go", "package app\n\nfunc A() {}\n")
		commitFile(repo, "sub/go.mod", "module example.com/app/sub\n\ngo 1.25\n")
		commitFile(repo, "sub/s.go", "package sub\n\nfunc S() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t.\n\t./sub\n)\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		report := scanGoBaseline(repo)
		Expect(coverageDiagnosticCodes(runGoScanJSON(repo))).NotTo(ContainElement("project_root_ambiguous"), "a self-use beside a sibling is not ambiguous")
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the self-use and the sibling leave the scan complete")
	})

	It("draws project_root_ambiguous for a nested go.work that a use entry names, and says which path it is and that its files are still analysed", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a/go.mod", "module example.com/app/a\n\ngo 1.25\n")
		commitFile(repo, "a/go.work", "go 1.25\n\nuse ./x\n")
		commitFile(repo, "a/x/go.mod", "module example.com/app/a/x\n\ngo 1.25\n")
		commitFile(repo, "a/x/x.go", "package x\n\nfunc X() {}\n")
		commitFile(repo, "b/go.mod", "module example.com/app/b\n\ngo 1.25\n")
		commitFile(repo, "b/b.go", "package b\n\nfunc B() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t./a\n\t./b\n)\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		stdout := runGoScanJSON(repo)
		Expect(coverageDiagnosticCodes(stdout)).To(ContainElement("project_root_ambiguous"), "a use entry that names a nested go.work is ambiguous")
		message := goProjectDiagnosticMessage(stdout, "project_root_ambiguous")
		Expect(message).To(ContainSubstring("which holds its own go.work (a/go.work)"), "the message names the nested go.work's path: %s", message)
		Expect(message).To(ContainSubstring("The files under a are still analysed"), "the message says what Coach did about the files: %s", message)
		Expect(message).To(ContainSubstring("the use entry in go.work names a, which holds its own go.work (a/go.work)"), "the message names the go.work that holds the use entry: %s", message)
		Expect(message).To(ContainSubstring("Either edit can break the build, so run go build ./... in the root and a after it"), "the message says when the build can break: %s", message)
	})

	It("names the go.work that holds the use entry, once, when two workspaces name the same nested directory", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a/go.mod", "module example.com/app/a\n\ngo 1.25\n")
		commitFile(repo, "a/go.work", "go 1.25\n\nuse .\n")
		commitFile(repo, "b/go.mod", "module example.com/app/b\n\ngo 1.25\n")
		commitFile(repo, "b/go.work", "go 1.25\n\nuse ../a\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse ./a\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		stdout := runGoScanJSON(repo)
		ambiguous := 0
		for _, code := range coverageDiagnosticCodes(stdout) {
			if code == "project_root_ambiguous" {
				ambiguous++
			}
		}
		Expect(ambiguous).To(Equal(1), "two use entries that name one nested go.work draw one diagnostic")
		message := goProjectDiagnosticMessage(stdout, "project_root_ambiguous")
		Expect(message).To(ContainSubstring("the use entries in go.work and b/go.work name a,"), "every go.work that holds an entry is named: %s", message)

		commitFile(repo, "go.work", "go 1.25\n")
		after := goProjectDiagnosticMessage(runGoScanJSON(repo), "project_root_ambiguous")
		Expect(after).To(ContainSubstring("the use entry in b/go.work names a,"), "removing one entry leaves the diagnostic naming the other holder: %s", after)
	})

	It("refuses --suggest-project-config for a nested go.work, naming it and saying that suggest writes no policy", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a/go.mod", "module example.com/app/a\n\ngo 1.25\n")
		commitFile(repo, "a/go.work", "go 1.25\n\nuse ./x\n")
		commitFile(repo, "a/x/go.mod", "module example.com/app/a/x\n\ngo 1.25\n")
		commitFile(repo, "a/x/x.go", "package x\n\nfunc X() {}\n")
		commitFile(repo, "b/go.mod", "module example.com/app/b\n\ngo 1.25\n")
		commitFile(repo, "b/b.go", "package b\n\nfunc B() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t./a\n\t./b\n)\n")

		_, stderr, exitCode := runCoachSuggest(repo, "--baseline", "--suggest-project-config")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("the packages under a belong to more than one workspace"), "the refusal names the nested go.work's packages: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("cannot pick one root for them, so it writes no policy"), "the refusal says why suggest cannot choose: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("still analysed"), "suggest analyses nothing, so the refusal must not say the files are analysed: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("commit the edit before you rerun, because suggest reads HEAD"), "suggest reads HEAD, so an uncommitted edit does not change its answer: %s", stderr)
	})

	It("keeps project_root_duplicate for two spellings of one directory, distinct from project_root_ambiguous", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "sub/go.mod", "module example.com/app/sub\n\ngo 1.25\n")
		commitFile(repo, "sub/s.go", "package sub\n\nfunc S() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t./sub\n\tsub\n)\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		codes := coverageDiagnosticCodes(runGoScanJSON(repo))
		Expect(codes).To(ContainElement("project_root_duplicate"), "two spellings of sub list it twice")
		Expect(codes).NotTo(ContainElement("project_root_ambiguous"), "a directory with no go.work of its own is not ambiguous")
	})

	It("names the go.work of a sub-workspace whose use entry is .., and the build advice runs in that directory and in the root", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a.go", "package app\n\nfunc A() {}\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse .\n")
		commitFile(repo, "sub/go.mod", "module example.com/app/sub\n\ngo 1.25\n")
		commitFile(repo, "sub/s.go", "package sub\n\nfunc S() {}\n")
		commitFile(repo, "sub/go.work", "go 1.25\n\nuse (\n\t.\n\t..\n)\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		message := goProjectDiagnosticMessage(runGoScanJSON(repo), "project_root_ambiguous")
		Expect(message).To(ContainSubstring("the use entry in sub/go.work names the root, which holds its own go.work (go.work)"), "the message names the go.work that holds the entry: %s", message)
		Expect(message).To(ContainSubstring("run go build ./... in sub and the root after it"), "the advice names the holder's directory as well as the root: %s", message)
	})

	It("draws no ambiguity for a self-use spelled ./, ./., or \"./\"", func() {
		for _, spelling := range []string{"./", "./.", `"./"`} {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "a.go", "package app\n\nfunc A() {}\n")
			commitFile(repo, "go.work", "go 1.25\n\nuse "+spelling+"\n")
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

			stdout := runGoScanJSON(repo)
			Expect(coverageDiagnosticCodes(stdout)).NotTo(ContainElement("project_root_ambiguous"), "use %s names the workspace's own directory", spelling)
			Expect(decodeCoachReport(stdout).ProjectCoverage.Complete).To(BeTrue(), "use %s leaves the scan complete", spelling)
		}
	})

	It("says the packages belong to more than one workspace, not two, when more than two go.work files hold the directory's entries", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a/go.mod", "module example.com/app/a\n\ngo 1.25\n")
		commitFile(repo, "a/go.work", "go 1.25\n\nuse .\n")
		commitFile(repo, "b/go.mod", "module example.com/app/b\n\ngo 1.25\n")
		commitFile(repo, "b/go.work", "go 1.25\n\nuse (\n\t.\n\t../a\n)\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t.\n\t./a\n)\n")

		_, stderr, exitCode := runCoachSuggest(repo, "--baseline", "--suggest-project-config")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("the packages under a belong to more than one workspace"), "three workspaces hold a's packages, so two is false: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("belong to two workspaces"), "%s", stderr)
	})

	It("says removing every use entry that names the directory clears it, when one go.work spells the directory twice", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "a/go.mod", "module example.com/app/a\n\ngo 1.25\n")
		commitFile(repo, "a/go.work", "go 1.25\n\nuse .\n")
		commitFile(repo, "go.work", "go 1.25\n\nuse (\n\t./a\n\ta\n)\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		message := goProjectDiagnosticMessage(runGoScanJSON(repo), "project_root_ambiguous")
		Expect(message).To(ContainSubstring("Removing every use entry that names a from go.work, or removing a/go.work, clears this diagnostic"), "removing one spelling leaves the other, so the advice must cover every entry: %s", message)
	})
})
