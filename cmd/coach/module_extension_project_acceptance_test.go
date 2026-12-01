package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// The project side of .mts and .cts support (#1065, Task B): a project lists them, the layer rules read the imports in
// them, an import written with the emitted extension (.mjs, .cjs) reaches them, and the G9 rule judges them as it
// judges a .ts file, except a declaration file, which declares types and holds nothing for a rule to read.
var _ = Describe("A TypeScript project reads .mts and .cts sources as it reads .ts sources", Label("ts-project-backend"), func() {
	const layerPolicy = `{"schema_version":"1","roots":["."],"layers":[{"name":"ui","prefixes":["src/ui"]},{"name":"data","prefixes":["src/data"]}],"forbidden_imports":[{"from":"data","to":"ui"}]}` + "\n"
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const listsSrc = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src"]}` + "\n"
	const listsOnlyOK = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src/ok.ts"]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	baseline := func(policy string, files map[string]string, scope ...string) scanOutcome {
		repo := tsRepoWithPolicy(policy, files)
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, scope...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
	}

	layerViolationPaths := func(outcome scanOutcome) []string {
		var paths []string
		for _, change := range decodeCoachReport(outcome.stdout).ProjectChanges {
			if change.RuleID == layerViolationRule {
				paths = append(paths, change.PrimaryAnchor.Path)
			}
		}
		return paths
	}

	DescribeTable("a layer rule reads the import in a listed file, written with the emitted extension",
		func(target, specifier, importer string) {
			outcome := baseline(layerPolicy, map[string]string{
				"tsconfig.json": listsSrc,
				target:          "export const label = \"ok\";\n",
				importer:        "import { label } from \"" + specifier + "\";\nexport const items = [label];\n",
			})

			Expect(layerViolationPaths(outcome)).To(ConsistOf(importer), "stdout: %.600s", outcome.stdout)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		},
		Entry("an .mts importer of an .mts file through .mjs", "src/ui/button.mts", "../ui/button.mjs", "src/data/store.mts"),
		Entry("a .cts importer of a .cts file through .cjs", "src/ui/button.cts", "../ui/button.cjs", "src/data/store.cts"),
		Entry("a .ts importer of an .mts file through .mjs", "src/ui/button.mts", "../ui/button.mjs", "src/data/store.ts"),
		Entry("an .mts importer of a .ts file through .js, the control that passes before the change", "src/ui/button.ts", "../ui/button.js", "src/data/store.ts"),
	)

	DescribeTable("a source no tsconfig lists is a first-party source Coach did not analyse",
		func(unlisted string) {
			outcome := baseline(rootPolicy, map[string]string{"tsconfig.json": listsOnlyOK, "src/ok.ts": "export const ok = 1;\n", unlisted: "export const left = 1;\n"})

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(coverage.Diagnostics).To(ContainElement(HaveField("Message", ContainSubstring(unlisted))), "%+v", coverage.Diagnostics)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		},
		Entry("an .mts file", "src/left.mts"),
		Entry("a .cts file", "src/left.cts"),
		Entry("a .ts file, the control that passes before the change", "src/left.ts"),
	)

	DescribeTable("a source that does not parse is named",
		func(broken string) {
			outcome := baseline(rootPolicy, map[string]string{"tsconfig.json": listsSrc, "src/ok.ts": "export const ok = 1;\n", broken: "export const broken = ;\n"})

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileSyntaxError, broken)).To(BeTrue(), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		},
		Entry("an .mts file", "src/broken.mts"),
		Entry("a .cts file", "src/broken.cts"),
		Entry("a .ts file, the control that passes before the change", "src/broken.ts"),
	)

	DescribeTable("a declaration file is never named, listed or not, parsed or not",
		func(declaration string) {
			outcome := baseline(rootPolicy, map[string]string{"tsconfig.json": listsOnlyOK, "src/ok.ts": "export const ok = 1;\n", declaration: "declare const x: ;\n"})

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(coverage.Diagnostics).NotTo(ContainElement(HaveField("Message", ContainSubstring(declaration))), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		},
		Entry("a .d.mts file", "src/types.d.mts"),
		Entry("a .d.cts file", "src/types.d.cts"),
		Entry("a .d.ts file, the control that passes before the change", "src/types.d.ts"),
	)

	DescribeTable("a test file is judged by the scope, as a .ts test file is",
		func(test string) {
			files := map[string]string{"tsconfig.json": listsOnlyOK, "src/ok.ts": "export const ok = 1;\n", test: "export const t = 1;\n"}

			production := baseline(rootPolicy, files)
			all := baseline(rootPolicy, files, "--scope", "all")

			Expect(decodeCoachReport(production.stdout).ProjectCoverage.Complete).To(BeTrue(), "out of scope under production: %.400s", production.stdout)
			Expect(production.exitCode).To(Equal(0), "stderr: %s", production.stderr)
			Expect(decodeCoachReport(all.stdout).ProjectCoverage.Complete).To(BeFalse(), "in scope under --scope all: %.400s", all.stdout)
			Expect(all.exitCode).To(Equal(3), "stderr: %s", all.stderr)
		},
		Entry("a .test.mts file", "src/a.test.mts"),
		Entry("a .spec.cts file", "src/a.spec.cts"),
		Entry("a .test.ts file, the control that passes before the change", "src/a.test.ts"),
	)
})
