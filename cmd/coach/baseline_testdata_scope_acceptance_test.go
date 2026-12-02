package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	testdataGoSource = "package fixture\n\nfunc Update(input *int) {\n\t*input = 1\n}\n"
	testdataTSSource = "export function setupCounter(element: HTMLButtonElement) {\n  element.innerHTML = 'count is 0'\n}\n"
)

func excludedCount(report *codesignal.Report, reason, language string) int {
	for _, group := range report.Coverage.Excluded {
		if group.Reason == reason && group.Language == language {
			return group.Count
		}
	}
	return 0
}

var _ = Describe("coach codesignal --baseline leaves code committed under a testdata directory out of production scope (#1080)", func() {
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
		It("reports the code of the repository and not the Go and TypeScript files under testdata", func() {
			report, stderr := runCoachCodesignalBaseline(newRepositoryWithCodeUnderTestdata())
			Expect(stderr).To(BeEmpty())

			Expect(signalsForPath(report, "pkg/a.go")).NotTo(BeEmpty(), "the Go control file outside testdata is analysed")
			Expect(signalsForPath(report, "app/src/counter.ts")).NotTo(BeEmpty(), "the TypeScript control file outside testdata is analysed")
			Expect(signalsForPath(report, "testdata/t.go")).To(BeEmpty())
			Expect(signalsForPath(report, "testdata/app/src/counter.ts")).To(BeEmpty(), "a project that sits under testdata is not first-party code")
		})

		It("accounts for what it left out in coverage.excluded, by language", func() {
			report, stderr := runCoachCodesignalBaseline(newRepositoryWithCodeUnderTestdata())
			Expect(stderr).To(BeEmpty())

			Expect(excludedCount(report, "excluded", "go")).To(Equal(1))
			Expect(excludedCount(report, "excluded", "typescript")).To(Equal(1))
			Expect(report.Summary.FilesAnalyzed).To(Equal(2), "only the two control files are read")
		})
	})

	When("the path holds a testdata directory below other directories, or no tsconfig reaches the file", func() {
		DescribeTable("a Go or TypeScript file whose path has a testdata component is excluded; a name that only contains the word is not",
			func(path, source string, language string, wantExcluded bool) {
				repo := newTempGitRepo()
				commitFile(repo, "keep.go", testdataGoSource)
				commitFile(repo, path, source)

				report, stderr := runCoachCodesignalBaseline(repo)
				Expect(stderr).To(BeEmpty())

				if wantExcluded {
					Expect(signalsForPath(report, path)).To(BeEmpty())
					Expect(excludedCount(report, "excluded", language)).To(Equal(1))
					return
				}
				Expect(signalsForPath(report, path)).NotTo(BeEmpty())
				Expect(excludedCount(report, "excluded", language)).To(BeZero())
			},
			Entry("Go file in a nested testdata directory", "internal/x/testdata/y.go", testdataGoSource, "go", true),
			Entry("Go test file in testdata is a fixture, not a test", "testdata/fixture_test.go", testdataGoSource, "go", true),
			Entry("TypeScript file in testdata with no tsconfig", "pkg/testdata/z.ts", testdataTSSource, "typescript", true),
			Entry("Go file in a directory whose name only contains testdata", "mytestdata/y.go", testdataGoSource, "go", false),
			Entry("TypeScript file in a directory whose name only contains testdata", "testdata2/z.ts", testdataTSSource, "typescript", false),
		)
	})

	When("--scope all is given", func() {
		It("keeps the files under testdata, labelled excluded, whatever the tsconfig says", func() {
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(newRepositoryWithCodeUnderTestdata(), "--scope", "all", "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			var report codesignal.Report
			Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)

			for _, path := range []string{"testdata/t.go", "testdata/app/src/counter.ts"} {
				signals := signalsForPath(&report, path)
				Expect(signals).NotTo(BeEmpty(), "--scope all keeps %s", path)
				Expect(signals[0].SourceScope).To(Equal("excluded"), "%s has one label under every scope", path)
			}
		})
	})
})
