package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/domain"
)

// The lab of GitHub issue #1019, as capabilities-gaps reproduced it: a tsconfig.json at the root, sources under src, and
// a policy whose roots is ["src"].
const (
	issue1019TSConfig = `{"compilerOptions":{"strict":true,"module":"esnext","target":"es2022"},"include":["src"]}`
	issue1019Store    = `export function get(){ return 1 }`
	issue1019Handler  = `import {get} from "../store/s"; export function h(){ return get() }`
	issue1019Policy   = `{"schema_version":"1","language":"typescript","roots":["src"],"layers":[{"name":"handlers","prefixes":["src/handlers"]},{"name":"store","prefixes":["src/store"]}],"forbidden_imports":[{"from":"store","to":"handlers"}]}`

	// What the issue says is wrong, and what it says a cause may not claim.
	issue1019Denial = "no tsconfig.json was discovered while"
)

func issue1019Lab(policy string) string {
	return tsRepoWithPolicy(policy, map[string]string{
		"tsconfig.json":     issue1019TSConfig,
		"src/store/s.ts":    issue1019Store,
		"src/handlers/h.ts": issue1019Handler,
	})
}

func noProjectConfigDiagnostic(coverage *domain.Coverage) (domain.Diagnostic, bool) {
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Code == "ts_no_project_config" {
			return diagnostic, true
		}
	}
	return domain.Diagnostic{}, false
}

var _ = Describe("A TypeScript scan whose policy roots hold no tsconfig.json says so truthfully when one exists outside them (GitHub issue #1019)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(repo string, extra ...string) ([]byte, []byte, int) {
		return runCoachCodesignalBaselineRaw(repo, append([]string{"--project-config", coachConfigPath, "--no-interactive"}, extra...)...)
	}

	When("the tsconfig.json is at the repository root and the roots are [\"src\"]", func() {
		It("names the roots, the tsconfig outside them and both remedies, and does not say that no tsconfig exists", func() {
			stdout, stderr, exitCode := scan(issue1019Lab(issue1019Policy), "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			diagnostic, found := noProjectConfigDiagnostic(report.ProjectCoverage)
			Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
			Expect(diagnostic.Message).To(ContainSubstring("under the policy's roots (src)"))
			Expect(diagnostic.Message).To(ContainSubstring("exists outside them (tsconfig.json)"))
			Expect(diagnostic.Message).To(ContainSubstring(`add its directory (".") to the roots`))
			Expect(diagnostic.Message).To(ContainSubstring("put a tsconfig.json under a root"))
			Expect(diagnostic.Message).NotTo(ContainSubstring(issue1019Denial))
		})

		It("is still incomplete, as it was: the verdict, the code and the exit status are not what the issue is about", func() {
			stdout, stderr, exitCode := scan(issue1019Lab(issue1019Policy), "--format=json", "--fail-on-incomplete-coverage")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage.Complete).To(BeFalse())
			Expect(report.ProjectCoverage.Counts["tsconfig_count"]).To(Equal(0))
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})

		It("says the same on the first screen of the text report", func() {
			stdout, _, _ := scan(issue1019Lab(issue1019Policy))

			Expect(string(stdout)).To(ContainSubstring("cause: ts_no_project_config: no tsconfig.json was discovered under the policy's roots (src)"))
			Expect(string(stdout)).NotTo(ContainSubstring(issue1019Denial))
		})
	})

	When("the roots are [\".\"], the only change the issue's control makes", func() {
		It("is complete, with no diagnostic", func() {
			policy := `{"schema_version":"1","language":"typescript","roots":["."],"layers":[],"forbidden_imports":[]}`

			stdout, stderr, exitCode := scan(issue1019Lab(policy), "--format=json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
			_, found := noProjectConfigDiagnostic(report.ProjectCoverage)
			Expect(found).To(BeFalse())
		})
	})

	When("the tsconfig.json at the root only references projects, and the project's own tsconfig.json is under the roots", func() {
		It("opens that project and names no tsconfig at all, so the cause never points at the solution file", func() {
			repo := tsRepoWithPolicy(issue1019Policy, map[string]string{
				"tsconfig.json":     `{"files":[],"references":[{"path":"./src"}]}`,
				"src/tsconfig.json": `{"compilerOptions":{"composite":true,"strict":true,"module":"esnext","target":"es2022"},"include":["."]}`,
				"src/store/s.ts":    issue1019Store,
				"src/handlers/h.ts": issue1019Handler,
			})

			stdout, stderr, exitCode := scan(repo, "--format=json", "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
			_, found := noProjectConfigDiagnostic(report.ProjectCoverage)
			Expect(found).To(BeFalse())
		})
	})

	When("no tsconfig.json exists anywhere in the repository", func() {
		It("keeps the sentence it has always said", func() {
			repo := tsRepoWithPolicy(issue1019Policy, map[string]string{"src/store/s.ts": issue1019Store})

			stdout, _, _ := scan(repo, "--format=json")

			diagnostic, found := noProjectConfigDiagnostic(decodeCoachReport(stdout).ProjectCoverage)
			Expect(found).To(BeTrue())
			Expect(diagnostic.Message).To(Equal("no tsconfig.json was discovered while .ts/.tsx sources were provided"))
		})
	})

	When("tsconfig.json files exist in more than one directory above the root", func() {
		It("names each of them in path order, and says to add their directories", func() {
			policy := `{"schema_version":"1","language":"typescript","roots":["packages/a"],"layers":[],"forbidden_imports":[]}`
			repo := tsRepoWithPolicy(policy, map[string]string{
				"tsconfig.json":          issue1019TSConfig,
				"packages/tsconfig.json": issue1019TSConfig,
				"packages/a/s.ts":        issue1019Store,
			})

			stdout, _, _ := scan(repo, "--format=json")

			diagnostic, found := noProjectConfigDiagnostic(decodeCoachReport(stdout).ProjectCoverage)
			Expect(found).To(BeTrue())
			Expect(diagnostic.Message).To(ContainSubstring("under the policy's roots (packages/a)"))
			Expect(diagnostic.Message).To(ContainSubstring("exist outside them (packages/tsconfig.json, tsconfig.json)"))
			Expect(diagnostic.Message).To(ContainSubstring(`add their directories ("packages", ".") to the roots`))
		})
	})

	When("a tsconfig.json exists beside the root and not above it, which the roots [\"src\"] do not contain", func() {
		It("names it and the directory to add, and does not say that no tsconfig exists", func() {
			repo := tsRepoWithPolicy(issue1019Policy, map[string]string{
				"lib/tsconfig.json": issue1019TSConfig,
				"lib/l.ts":          issue1019Store,
				"src/store/s.ts":    issue1019Store,
			})

			stdout, _, _ := scan(repo, "--format=json")

			diagnostic, found := noProjectConfigDiagnostic(decodeCoachReport(stdout).ProjectCoverage)
			Expect(found).To(BeTrue())
			Expect(diagnostic.Message).To(ContainSubstring("under the policy's roots (src)"))
			Expect(diagnostic.Message).To(ContainSubstring("exists outside them (lib/tsconfig.json)"))
			Expect(diagnostic.Message).To(ContainSubstring(`add its directory ("lib") to the roots`))
			Expect(diagnostic.Message).NotTo(ContainSubstring(issue1019Denial))
		})
	})
})
