package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// GitHub issue #1111: the project rules follow --scope. At the default scope (production) a test file is out of scope for
// the project rules as it is for the file-local ones, so a forbidden import from a test file is no finding, the file is
// listed under coverage.excluded in the same report, and layer_membership does not count it. Under --scope all the test
// file is in scope: its finding appears, stamped source_scope test_only, and it is counted. A production file's finding
// is reported under both scopes and stamped production. The expectations are the issue's acceptance criteria 1 to 4, 8 and
// 9, written before the change.
var _ = Describe("The project layer rules follow --scope for Go (GitHub issue #1111)", func() {
	const goModule = "module example.com/scopeapp\n\ngo 1.25\n"
	const libSource = "package lib\n\nconst Name = \"lib\"\n"
	const appSource = "package app\n\nfunc Name() string { return \"app\" }\n"
	const appImportingLib = "package app\n\nimport \"example.com/scopeapp/lib\"\n\nfunc Name() string { return lib.Name }\n"
	const appTestImportingLib = "package app\n\nimport (\n\t\"testing\"\n\n\t\"example.com/scopeapp/lib\"\n)\n\nfunc TestName(t *testing.T) { _ = lib.Name }\n"
	const policy = `{"schema_version":"1","roots":["."],"layers":[{"name":"app","prefixes":["app"]},{"name":"lib","prefixes":["lib"]}],"forbidden_imports":[{"from":"app","to":"lib"}]}` + "\n"

	repoWith := func(appFile string) string {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModule)
		commitFile(repo, "lib/lib.go", libSource)
		commitFile(repo, "app/app.go", appFile)
		commitFile(repo, "app/app_test.go", appTestImportingLib)
		commitFile(repo, "project.json", policy)
		return repo
	}

	baseline := func(repo string, scope ...string) []byte {
		args := append([]string{"--project-config", "project.json", "--format=json"}, scope...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		return stdout
	}

	When("only a test file imports the forbidden layer", func() {
		It("reports no layer finding at the default scope, lists the test file as excluded and does not count it in the same report", func() {
			stdout := baseline(repoWith(appSource))
			report := decodeCoachReport(stdout)

			Expect(projectChangesOf(stdout, layerViolationRule)).To(BeEmpty(), "the test file is out of scope: %.600s", stdout)
			Expect(excludedFiles(report, "test_only", "go")).To(Equal(1), "%+v", report.Coverage.Excluded)
			Expect(report.LayerMembership).NotTo(BeNil(), "%.400s", stdout)
			Expect(report.LayerMembership.Head.AnalyzedFiles).To(Equal(2), "app.go and lib.go; the test file is not counted")
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
		})

		It("reports the test file's finding, stamped test_only, under --scope all, and counts the file", func() {
			stdout := baseline(repoWith(appSource), "--scope", "all")
			report := decodeCoachReport(stdout)

			changes := projectChangesOf(stdout, layerViolationRule)
			Expect(projectChangePaths(changes)).To(ConsistOf("app/app_test.go"), "%.600s", stdout)
			Expect(changes[0].SourceScope).To(Equal("test_only"))
			Expect(sourceScopeForPath(stdout, "app/app_test.go")).To(Equal("test_only"), "the finding's signal carries the scope too")
			Expect(excludedFiles(report, "test_only", "go")).To(BeZero(), "nothing is left out under all: %+v", report.Coverage.Excluded)
			Expect(report.LayerMembership.Head.AnalyzedFiles).To(Equal(3), "the test file is counted under all")
		})
	})

	When("a production file in the same package imports the forbidden layer too", func() {
		DescribeTable("the production finding is reported, and stamped production, under both scopes",
			func(scope []string) {
				stdout := baseline(repoWith(appImportingLib), scope...)

				changes := projectChangesOf(stdout, layerViolationRule)
				Expect(changes).To(HaveLen(1), "one finding for the package pair: %.600s", stdout)
				Expect(changes[0].PrimaryAnchor.Path).To(Equal("app/app.go"))
				Expect(changes[0].SourceScope).To(Equal("production"))
			},
			Entry("under the default scope", []string(nil)),
			Entry("under --scope all", []string{"--scope", "all"}),
		)

		It("anchors the finding on the production file even when a test file's path sorts before it", func() {
			repo := repoWith(appSource)
			commitFile(repo, "app/zeta.go", appImportingLib)

			stdout := baseline(repo, "--scope", "all")

			changes := projectChangesOf(stdout, layerViolationRule)
			Expect(changes).To(HaveLen(1), "one finding for the package pair: %.600s", stdout)
			Expect(changes[0].PrimaryAnchor.Path).To(Equal("app/zeta.go"), "app/app_test.go sorts first and is only related")
			Expect(changes[0].SourceScope).To(Equal("production"))
		})
	})
})

var _ = Describe("The project layer rules follow --scope for TypeScript (GitHub issue #1111)", Label("ts-project-backend"), func() {
	const policy = `{"schema_version":"1","roots":["."],"layers":[{"name":"app","prefixes":["app"]},{"name":"lib","prefixes":["lib"]}],"forbidden_imports":[{"from":"app","to":"lib"}]}` + "\n"
	const tsconfig = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["app","lib"]}` + "\n"
	const lib = "export const name = \"lib\";\n"
	const importsLib = "import { name } from \"../lib/l\";\nexport const used = name;\n"
	const quiet = "export const used = 1;\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	repoWith := func(page string) string {
		return tsRepoWithPolicy(policy, map[string]string{"tsconfig.json": tsconfig, "lib/l.ts": lib, "app/page.ts": page, "app/page.test.ts": importsLib})
	}

	scan := func(repo string, scope ...string) []byte {
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json"}, scope...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		return stdout
	}

	When("only a test file imports the forbidden layer", func() {
		It("reports no layer finding at the default scope, lists the test file as excluded and does not count it in the same report", func() {
			stdout := scan(repoWith(quiet))
			report := decodeCoachReport(stdout)

			Expect(projectChangesOf(stdout, layerViolationRule)).To(BeEmpty(), "the test file is out of scope: %.600s", stdout)
			Expect(excludedFiles(report, "test_only", "typescript")).To(Equal(1), "%+v", report.Coverage.Excluded)
			Expect(report.LayerMembership).NotTo(BeNil(), "%.400s", stdout)
			Expect(report.LayerMembership.Head.AnalyzedFiles).To(Equal(2), "page.ts and l.ts; the test file is not counted")
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
		})

		It("reports the test file's finding, stamped test_only, under --scope all, and counts the file", func() {
			stdout := scan(repoWith(quiet), "--scope", "all")
			report := decodeCoachReport(stdout)

			changes := projectChangesOf(stdout, layerViolationRule)
			Expect(projectChangePaths(changes)).To(ConsistOf("app/page.test.ts"), "%.600s", stdout)
			Expect(changes[0].SourceScope).To(Equal("test_only"))
			Expect(sourceScopeForPath(stdout, "app/page.test.ts")).To(Equal("test_only"), "the finding's signal carries the scope too")
			Expect(excludedFiles(report, "test_only", "typescript")).To(BeZero(), "%+v", report.Coverage.Excluded)
			Expect(report.LayerMembership.Head.AnalyzedFiles).To(Equal(3))
		})
	})

	When("a production file in the same layer imports the forbidden layer too", func() {
		DescribeTable("the production finding is reported, and stamped production, under both scopes",
			func(scope []string, wantFindings []string) {
				stdout := scan(repoWith(importsLib), scope...)

				changes := projectChangesOf(stdout, layerViolationRule)
				Expect(projectChangePaths(changes)).To(ConsistOf(wantFindings), "%.600s", stdout)
				for _, change := range changes {
					if change.PrimaryAnchor.Path == "app/page.ts" {
						Expect(change.SourceScope).To(Equal("production"))
					}
				}
			},
			Entry("under the default scope", []string(nil), []string{"app/page.ts"}),
			Entry("under --scope all, where the test file's finding is alongside it", []string{"--scope", "all"}, []string{"app/page.ts", "app/page.test.ts"}),
		)
	})

	When("a production file imports a test-classified file of the forbidden layer", func() {
		DescribeTable("the production file's import is still a finding, because the scope decides which files are judged and not what they may import",
			func(target string, scope []string) {
				repo := tsRepoWithPolicy(policy, map[string]string{
					"tsconfig.json": tsconfig,
					target:          lib,
					"app/page.ts":   "import { name } from \"../" + strings.TrimSuffix(target, ".ts") + "\";\nexport const used = name;\n",
				})

				stdout := scan(repo, scope...)

				changes := projectChangesOf(stdout, layerViolationRule)
				Expect(projectChangePaths(changes)).To(ConsistOf("app/page.ts"), "%.600s", stdout)
				Expect(changes[0].SourceScope).To(Equal("production"))
			},
			Entry("a __mocks__ file, at the default scope", "lib/__mocks__/m.ts", []string(nil)),
			Entry("a __mocks__ file, under --scope all", "lib/__mocks__/m.ts", []string{"--scope", "all"}),
			Entry("a .spec.ts file, at the default scope", "lib/m.spec.ts", []string(nil)),
			Entry("a .spec.ts file, under --scope all", "lib/m.spec.ts", []string{"--scope", "all"}),
		)
	})
})
