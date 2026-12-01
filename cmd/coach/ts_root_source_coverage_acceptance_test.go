package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The three #1031 rows. Their expectations come from #1031's acceptance criteria and from docs/cli-codesignal.md:
// --fail-on-incomplete-coverage exits 3 when required coverage is incomplete, TypeScript source with no tsconfig.json
// keeps its own diagnostic, and a TypeScript root whose candidate files were not all incorporated makes the model
// incomplete. None of them is read from Coach's output.
var _ = Describe("A TypeScript project analysis reports coverage incomplete when a declared root's sources no tsconfig covers (#1031)", Label("ts-project-backend"), func() {
	const twoRootsPolicy = `{"schema_version":"1","roots":["a","b"]}` + "\n"
	const storeLayerPolicyJSON = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"handlers","prefixes":["src/handlers"]},{"name":"store","prefixes":["src/store"]}],"forbidden_imports":[{"from":"store","to":"handlers"}]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("the policy declares two roots, the first holds a tsconfig, and the second holds TypeScript with no tsconfig", func() {
		It("reports project coverage incomplete, names the second root, and exits 3 under --fail-on-incomplete-coverage (#1031 criteria 1 and 2)", func() {
			repo := tsRepoWithPolicy(twoRootsPolicy, map[string]string{
				"a/tsconfig.json": tsProjectTSConfigJSON,
				"a/x.ts":          "export const X = 1;\n",
				"b/y.ts":          "export const Y = 2;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "b/y.ts is TypeScript under a declared root that no tsconfig covers: %+v", report.ProjectCoverage)
			Expect(diagnosticNamingRoot(report.ProjectCoverage, "b")).To(BeTrue(), "a coverage diagnostic names root b: %+v", report.ProjectCoverage.Diagnostics)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("both roots hold a tsconfig that covers their TypeScript", func() {
		It("states that coverage is complete, because every source is analysed, and exits 0 (control)", func() {
			repo := tsRepoWithPolicy(twoRootsPolicy, map[string]string{
				"a/tsconfig.json": tsProjectTSConfigJSON,
				"b/tsconfig.json": tsProjectTSConfigJSON,
				"a/x.ts":          "export const X = 1;\n",
				"b/y.ts":          "export const Y = 2;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(2), "both roots' sources are analysed: %+v", report.ProjectCoverage.Counts)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "every declared source is analysed: %+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})
	})

	When("the one root's tsconfig include reaches only part of the root's TypeScript, and a policy layer matches the part it leaves out", func() {
		It("names the store layer and the count of its unanalysed files in a coverage diagnostic, sets complete false, and exits 3 (#1031 row 3, #1065 row 6)", func() {
			repo := tsRepoWithPolicy(storeLayerPolicyJSON, map[string]string{
				"tsconfig.json":     `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src/handlers"]}` + "\n",
				"src/handlers/h.ts": "import { S } from \"../store/s\";\nexport const H = S;\n",
				"src/store/s.ts":    "export const S = 1;\n",
				"src/extra/e.ts":    "export const E = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticNamingLayerAndCount(report.ProjectCoverage, "store", 1)).To(BeTrue(), "a coverage diagnostic names the store layer and the one unanalysed store file: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "the store layer's source is unlisted, and the owner ruled that complete turns false (#1065): %+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("the one root holds a package with its own tsconfig and a TypeScript file beside it that no tsconfig lists", func() {
		It("analyses the package's source, and names the root and the one unlisted file in a coverage diagnostic (#1031 control)", func() {
			repo := tsRepoWithPolicy(`{"schema_version":"1","roots":["."]}`+"\n", map[string]string{
				"pkg/tsconfig.json": tsProjectTSConfigJSON,
				"pkg/p.ts":          "export const P = 1;\n",
				"top.ts":            "export const T = 1;\n",
			})

			stdout, _, _ := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(1), "pkg/p.ts is analysed: %+v", report.ProjectCoverage.Counts)
			Expect(diagnosticNamingRootAndCount(report.ProjectCoverage, ".", 1)).To(BeTrue(), "a coverage diagnostic names root . and the one unlisted file, top.ts: %+v", report.ProjectCoverage.Diagnostics)
		})
	})

	When("a nested root's files are listed by the tsconfig of the root above it, which leaves one of them out", func() {
		It("names the nested root and the one unlisted file, sets complete false, and exits 3 (#1031 Key B, nested root; #1065)", func() {
			repo := tsRepoWithPolicy(`{"schema_version":"1","roots":[".","src"]}`+"\n", map[string]string{
				"tsconfig.json":     `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src/handlers"]}` + "\n",
				"src/handlers/h.ts": "export const H = 1;\n",
				"src/extra/e.ts":    "export const E = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticNamingRootAndCount(report.ProjectCoverage, "src", 1)).To(BeTrue(), "a coverage diagnostic names root src and its one unlisted file: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "src/extra/e.ts is a first-party source under a declared root that no tsconfig lists: %+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})

	When("a sibling root's files are listed by a tsconfig outside it, which leaves one of them out", func() {
		It("names the sibling root and the one unlisted file, sets complete false, and exits 3 (#1031 Key B, sibling root; #1065)", func() {
			repo := tsRepoWithPolicy(`{"schema_version":"1","roots":["app","lib"]}`+"\n", map[string]string{
				"app/tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["./**/*.ts","../lib/core.ts"]}` + "\n",
				"app/main.ts":       "export const M = 1;\n",
				"lib/core.ts":       "export const C = 1;\n",
				"lib/extra.ts":      "export const X = 1;\n",
			})

			stdout, stderr, exitCode := tsBaselineWithFlag(repo, "--baseline")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(diagnosticNamingRootAndCount(report.ProjectCoverage, "lib", 1)).To(BeTrue(), "a coverage diagnostic names root lib and its one unlisted file: %+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "lib/extra.ts is a first-party source under a declared root that no tsconfig lists: %+v", report.ProjectCoverage)
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		})
	})
})

// diagnosticNamingLayerAndCount is whether a coverage diagnostic names layer and carries count as a whole token.
func diagnosticNamingLayerAndCount(coverage *domain.Coverage, layer string, count int) bool {
	layerToken := regexp.MustCompile(`\b` + regexp.QuoteMeta(layer) + `\b`)
	countToken := regexp.MustCompile(`\b` + strconv.Itoa(count) + `\b`)
	for _, diagnostic := range coverage.Diagnostics {
		if layerToken.MatchString(diagnostic.Message) && countToken.MatchString(diagnostic.Message) {
			return true
		}
	}
	return false
}

// diagnosticNamingRoot is whether a coverage diagnostic names root, by its path or as a quoted or path-prefixed token in its message.
func diagnosticNamingRoot(coverage *domain.Coverage, root string) bool {
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Path == root || strings.HasPrefix(diagnostic.Path, root+"/") {
			return true
		}
		if strings.Contains(diagnostic.Message, `"`+root+`"`) || strings.Contains(diagnostic.Message, root+"/") {
			return true
		}
	}
	return false
}

// diagnosticNamingRootAndCount is whether a coverage diagnostic is for root, by its path, and carries count as a whole token.
func diagnosticNamingRootAndCount(coverage *domain.Coverage, root string, count int) bool {
	countToken := regexp.MustCompile(`\b` + strconv.Itoa(count) + `\b`)
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Path == root && countToken.MatchString(diagnostic.Message) {
			return true
		}
	}
	return false
}
