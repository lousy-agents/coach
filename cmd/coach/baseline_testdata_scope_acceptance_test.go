package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	testdataGoSource  = "package fixture\n\nfunc Update(input *int) {\n\t*input = 1\n}\n"
	testdataTSSource  = "export function setupCounter(element: HTMLButtonElement) {\n  element.innerHTML = 'count is 0'\n}\n"
	testdataTSXSource = "export function Counter(element: HTMLButtonElement) {\n  element.innerHTML = 'count is 0'\n  return null\n}\n"
)

func excludedCount(report *codesignal.Report, reason, language string) int {
	for _, group := range report.Coverage.Excluded {
		if group.Reason == reason && group.Language == language {
			return group.Count
		}
	}
	return 0
}

var _ = Describe("coach codesignal --baseline leaves Go code committed under a testdata directory out of production scope (#1080)", func() {
	newRepositoryWithCodeUnderTestdata := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "pkg/a.go", testdataGoSource)
		commitFile(repo, "app/tsconfig.json", `{"include":["src"]}`)
		commitFile(repo, "app/src/counter.ts", testdataTSSource)
		commitFile(repo, "testdata/t.go", testdataGoSource)
		commitFile(repo, "testdata/app/tsconfig.json", `{"include":["src"]}`)
		commitFile(repo, "testdata/app/src/counter.ts", testdataTSSource)
		return repo
	}

	When("the default production scope is applied", func() {
		It("reports the Go code of the repository and not the Go file under testdata", func() {
			report, stderr := runCoachCodesignalBaseline(newRepositoryWithCodeUnderTestdata())
			Expect(stderr).To(BeEmpty())

			Expect(signalsForPath(report, "pkg/a.go")).NotTo(BeEmpty(), "the Go control file outside testdata is analysed")
			Expect(signalsForPath(report, "testdata/t.go")).To(BeEmpty())
		})

		It("accounts for the Go file it left out in coverage.excluded as test_only, and leaves TypeScript as it was", func() {
			report, stderr := runCoachCodesignalBaseline(newRepositoryWithCodeUnderTestdata())
			Expect(stderr).To(BeEmpty())

			Expect(excludedCount(report, "test_only", "go")).To(Equal(1))
			Expect(excludedCount(report, "excluded", "go")).To(BeZero(), "no new reason is introduced")
			Expect(excludedCount(report, "test_only", "typescript")).To(BeZero())
			Expect(excludedCount(report, "excluded", "typescript")).To(BeZero())
			Expect(report.Summary.FilesAnalyzed).To(Equal(3), "pkg/a.go and the two TypeScript files are read, the Go file under testdata is not")
		})

		It("still analyses a TypeScript project that sits under testdata, as a real application may keep its code there", func() {
			report, stderr := runCoachCodesignalBaseline(newRepositoryWithCodeUnderTestdata())
			Expect(stderr).To(BeEmpty())

			Expect(signalsForPath(report, "app/src/counter.ts")).NotTo(BeEmpty())
			Expect(signalsForPath(report, "testdata/app/src/counter.ts")).NotTo(BeEmpty())
		})
	})

	When("the path holds a testdata directory below other directories", func() {
		DescribeTable("a Go file whose path has a testdata component is left out as test_only; a name that only contains the word is not; a TypeScript or TSX file is analysed wherever it is",
			func(path, source, language string, wantLeftOut bool) {
				repo := newTempGitRepo()
				commitFile(repo, "keep.go", testdataGoSource)
				commitFile(repo, path, source)

				report, stderr := runCoachCodesignalBaseline(repo)
				Expect(stderr).To(BeEmpty())

				if wantLeftOut {
					Expect(signalsForPath(report, path)).To(BeEmpty())
					Expect(excludedCount(report, "test_only", language)).To(Equal(1))
					return
				}
				Expect(signalsForPath(report, path)).NotTo(BeEmpty())
				Expect(excludedCount(report, "test_only", language)).To(BeZero())
			},
			Entry("Go file in a nested testdata directory", "internal/x/testdata/y.go", testdataGoSource, "go", true),
			Entry("Go file in a directory below testdata", "testdata/src/y.go", testdataGoSource, "go", true),
			Entry("Go file in a directory whose name only contains testdata", "mytestdata/y.go", testdataGoSource, "go", false),
			Entry("Go file in a directory whose name starts with testdata", "testdata2/y.go", testdataGoSource, "go", false),
			Entry("TypeScript file in testdata with no tsconfig", "pkg/testdata/z.ts", testdataTSSource, "typescript", false),
			Entry("TSX file in testdata with no tsconfig", "pkg/testdata/z.tsx", testdataTSXSource, "tsx", false),
		)
	})

	When("a --build-target names the directory under testdata", func() {
		It("makes the Go file production under the default scope, because the build target's own production set decides, and leaves its label test_only under --scope all", func() {
			repo := newRepositoryWithCodeUnderTestdata()
			commitFile(repo, "go.mod", goModuleFile)

			production := decodedBaselineWith(repo, "--build-target", "./testdata")
			goSignals := signalsForPath(production, "testdata/t.go")
			Expect(goSignals).NotTo(BeEmpty())
			Expect(goSignals[0].SourceScope).To(Equal("production"))

			all := decodedBaselineWith(repo, "--scope", "all", "--build-target", "./testdata")
			Expect(signalsForPath(all, "testdata/t.go")[0].SourceScope).To(Equal("test_only"))
		})
	})

	When("--scope all is given", func() {
		It("keeps the Go file under testdata, labelled test_only, and labels the TypeScript file as it is on main", func() {
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(newRepositoryWithCodeUnderTestdata(), "--scope", "all", "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			var report codesignal.Report
			Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)

			goSignals := signalsForPath(&report, "testdata/t.go")
			Expect(goSignals).NotTo(BeEmpty(), "--scope all analyses the Go file under testdata")
			Expect(goSignals[0].SourceScope).To(Equal("test_only"))

			tsSignals := signalsForPath(&report, "testdata/app/src/counter.ts")
			Expect(tsSignals).NotTo(BeEmpty())
			Expect(tsSignals[0].SourceScope).To(Equal("unknown"), "a TypeScript file under testdata is labelled as any other under --scope all")
		})
	})
})

func decodedBaselineWith(repo string, extraArgs ...string) *codesignal.Report {
	GinkgoHelper()
	stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append(extraArgs, "--format=json")...)
	Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	var report codesignal.Report
	Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)
	return &report
}
