package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal leaves vendored code out of production scope (#277)", func() {
	const body = "package fixture\n\nfunc Update(input *int) {\n\t*input = 1\n}\n"
	const emptyBody = "package fixture\n\nfunc Update(input *int) {}\n"
	vendoredPaths := []string{"vendor/dep/dep.go", "web/node_modules/pkg/index.ts"}
	firstPartyPaths := []string{"src/vendor/widget.ts"}

	newRepository := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "pkg/a.go", body)
		commitFile(repo, "vendor/dep/dep.go", body)
		commitFile(repo, "web/tsconfig.json", `{"include":["src","node_modules"]}`)
		commitFile(repo, "web/node_modules/pkg/index.ts", testdataTSSource)
		commitFile(repo, "vendors/y.go", body)
		commitFile(repo, "src/vendor/widget.ts", testdataTSSource)
		return repo
	}

	When("--baseline runs at the default production scope", func() {
		It("does not analyse files under vendor or node_modules and records them as vendored", func() {
			report := decodedBaselineWith(newRepository())

			Expect(signalsForPath(report, "pkg/a.go")).NotTo(BeEmpty())
			Expect(signalsForPath(report, "vendors/y.go")).NotTo(BeEmpty(), "a directory that only starts with vendor is not vendored")
			for _, path := range vendoredPaths {
				Expect(signalsForPath(report, path)).To(BeEmpty(), path)
			}
			Expect(excludedCount(report, "vendored", "go")).To(Equal(1))
			Expect(excludedCount(report, "vendored", "typescript")).To(Equal(1))
		})

		It("analyses TypeScript under a vendor directory, which the TypeScript toolchain treats as first-party", func() {
			report := decodedBaselineWith(newRepository())

			Expect(signalsForPath(report, firstPartyPaths[0])).NotTo(BeEmpty())
		})

		It("discloses the withheld count and the flag that includes them in the text report", func() {
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(newRepository())
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("vendored: 2 files withheld; --scope all includes them"))
		})

		It("says so when vendored code is the only code in the repository, rather than reading as an all-clear", func() {
			repo := newTempGitRepo()
			commitFile(repo, "vendor/dep/dep.go", body)
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("vendored: 1 file withheld; --scope all includes them"))
		})

		It("prints no disclosure when nothing was vendored", func() {
			repo := newTempGitRepo()
			commitFile(repo, "pkg/a.go", body)
			stdout, _, _ := runCoachCodesignalBaselineRaw(repo)
			Expect(string(stdout)).NotTo(ContainSubstring("vendored"))
		})
	})

	When("--worktree edits a vendored file at the default production scope", func() {
		It("passes the strict coverage flag, names no unanalyzed change, and discloses the withheld file", func() {
			repo := newTempGitRepo()
			commitFile(repo, "pkg/a.go", body)
			commitFile(repo, "vendor/dep/dep.go", emptyBody)
			overwriteOnDisk(repo, "vendor/dep/dep.go", body)
			expectDirtyPorcelain(repo, " M vendor/dep/dep.go")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--worktree", "--fail-on-incomplete-coverage")
			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
			Expect(string(stdout)).NotTo(ContainSubstring("worktree_changes_not_analyzed"))
			Expect(string(stdout)).To(ContainSubstring("vendored: 1 file withheld; --scope all includes them"))
		})
	})

	When("--baseline runs with --scope all", func() {
		It("analyses vendored files as before and excludes nothing as vendored", func() {
			report := decodedBaselineWith(newRepository(), "--scope", "all")

			Expect(signalsForPath(report, "vendor/dep/dep.go")).NotTo(BeEmpty())
			Expect(signalsForPath(report, "web/node_modules/pkg/index.ts")).NotTo(BeEmpty())
			Expect(excludedCount(report, "vendored", "go")).To(BeZero())
		})
	})

	When("a diff against --base changes vendored files", func() {
		newDiff := func() (repo, base string) {
			repo = newTempGitRepo()
			base = commitFile(repo, "pkg/a.go", emptyBody)
			commitFile(repo, "vendor/dep/dep.go", emptyBody)
			commitFile(repo, "pkg/a.go", body)
			commitFile(repo, "vendor/dep/dep.go", body)
			return repo, base
		}

		It("leaves them out at production scope, records them as vendored, and discloses the count in text", func() {
			repo, base := newDiff()
			report, stderr := runCoachCodesignal(repo, base)
			Expect(stderr).To(BeEmpty())
			Expect(signalsForPath(report, "pkg/a.go")).NotTo(BeEmpty())
			Expect(signalsForPath(report, "vendor/dep/dep.go")).To(BeEmpty())
			Expect(excludedCount(report, "vendored", "go")).To(Equal(1))

			stdout, _, exitCode := runCoachCodesignalRaw(repo, base)
			Expect(exitCode).To(Equal(0))
			Expect(string(stdout)).To(ContainSubstring("vendored: 1 file withheld; --scope all includes them"))
		})

		It("analyses them under --scope all", func() {
			repo, base := newDiff()
			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--scope", "all", "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("vendor/dep/dep.go"))
			Expect(string(stdout)).NotTo(ContainSubstring(`"vendored"`))
		})
	})
})
