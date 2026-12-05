package main

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const unresolvedImportGapCode = "ts_reachability_unestablished_import_gap"

// A first-party import in the code searched for a handler that resolves to no file in the snapshot, and is neither a built-in
// module nor a package the project declares, leaves a module the search never reads. The covered code is the one #1255 uses:
// the file that registers the handler, the file that declares it, and the modules those import statically, transitively
// (#1260). baseUrl and paths are not resolved.
//
// Rows labelled "red" fail before the change; rows labelled "pin" assert behaviour that already holds and stay green.
var _ = Describe("coach codesignal --project-language typescript reads a handler's search as incomplete when the code searched for it imports a module that is not established (#1260)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	// manifestWith is a package.json that declares the compiler, plus devDependencies inside that object and topLevel after it.
	manifestWith := func(devDependencies, topLevel string) string {
		return fmt.Sprintf(`{"devDependencies":{"typescript":%q%s}%s}`, realTypescriptVersion(), devDependencies, topLevel)
	}
	manifest := func(topLevel string) string {
		return manifestWith("", topLevel)
	}

	scanWithManifest := func(packageJSON string, files map[string]string, extra ...string) (*codesignal.Report, int, []byte) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", packageJSON)
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		for name, source := range files {
			commitFile(repo, name, source)
		}
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)

		args := append([]string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}, extra...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		text, _, _ := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		return decodeCoachReport(stdout), exitCode, text
	}

	scan := func(files map[string]string) (*codesignal.Report, int, []byte) {
		GinkgoHelper()
		return scanWithManifest(manifest(""), files)
	}

	unresolvedGaps := func(report *codesignal.Report) []projectmodel.Diagnostic {
		var gaps []projectmodel.Diagnostic
		if report.ProjectCoverage == nil {
			return gaps
		}
		for _, d := range report.ProjectCoverage.Diagnostics {
			if d.Code == unresolvedImportGapCode {
				gaps = append(gaps, d)
			}
		}
		return gaps
	}

	expectIncompleteNaming := func(report *codesignal.Report, exitCode int, text []byte, file, specifier string) {
		GinkgoHelper()
		Expect(unresolvedGaps(report)).To(ConsistOf(And(
			HaveField("Path", file),
			HaveField("Message", ContainSubstring(specifier)),
		)), "one cause naming the file and the specifier: %+v", report.ProjectCoverage)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(exitCode).To(Equal(3), "stdout: %.600s", text)
		Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		Expect(string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
	}

	expectComplete := func(report *codesignal.Report, exitCode int) {
		GinkgoHelper()
		Expect(unresolvedGaps(report)).To(BeEmpty(), "%+v", report.ProjectCoverage)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).NotTo(Equal("incomplete"))
		Expect(exitCode).To(Equal(0))
	}

	DescribeTable("red: reads incomplete and names the file and the specifier, for an import in the handler's own file",
		func(moduleLines, specifier string) {
			report, exitCode, text := scan(map[string]string{
				"pkg/handlers/h.ts": coveredImportHandlerFile(moduleLines, "  console.log(g);\n"),
			})

			expectIncompleteNaming(report, exitCode, text, "pkg/handlers/h.ts", specifier)
		},
		Entry("a bare specifier that only baseUrl would make work", "import { g } from \"pkg/util/g\";\n", "pkg/util/g"),
		Entry("a relative specifier that names no file", "import { g } from \"../util/missing\";\n", "../util/missing"),
		Entry("a scoped specifier no package.json declares", "import { g } from \"@acme/util\";\n", "@acme/util"),
		Entry("a subpath of a package no package.json declares", "import { g } from \"left-pad/lib/g\";\n", "left-pad/lib/g"),
		Entry("a jsr: specifier, which is not a package this project declares", "import { g } from \"jsr:@std/path\";\n", "jsr:@std/path"),
		Entry("an npm: specifier, which is not a package this project declares", "import { g } from \"npm:left-pad\";\n", "npm:left-pad"),
		Entry("a default import", "import g from \"left-pad\";\n", "left-pad"),
		Entry("a namespace import", "import * as g from \"left-pad\";\n", "left-pad"),
		Entry("a side-effect import", "import \"left-pad\";\nconst g = 1;\n", "left-pad"),
		Entry("a re-export", "export { g } from \"left-pad\";\nconst g = 1;\n", "left-pad"),
		Entry("a star re-export", "export * from \"left-pad\";\nconst g = 1;\n", "left-pad"),
		Entry("a require of a string literal", "const g = require(\"left-pad\");\n", "left-pad"),
		Entry("an import = require", "import g = require(\"left-pad\");\n", "left-pad"),
		Entry("a value import beside a type-only specifier", "import { type T, g } from \"left-pad\";\nexport type { T };\n", "left-pad"),
	)

	It("red: reads incomplete when the unresolved import sits in a first-party module the handler's file imports", func() {
		report, exitCode, text := scan(map[string]string{
			"pkg/util/facade.ts": "import { g } from \"pkg/util/g\";\nexport const facade = g;\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("import { facade } from \"../util/facade\";\n", "  console.log(facade);\n"),
		})

		expectIncompleteNaming(report, exitCode, text, "pkg/util/facade.ts", "pkg/util/g")
	})

	It("red: reads incomplete when the unresolved import sits two static imports away from the handler's file", func() {
		report, exitCode, text := scan(map[string]string{
			"pkg/util/inner.ts":  "import { g } from \"pkg/util/g\";\nexport const inner = g;\n",
			"pkg/util/facade.ts": "export { inner } from \"./inner\";\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("import { inner } from \"../util/facade\";\n", "  console.log(inner);\n"),
		})

		expectIncompleteNaming(report, exitCode, text, "pkg/util/inner.ts", "pkg/util/g")
	})

	It("red: reads incomplete when the handler comes from an unresolved, undeclared import in the file that registers it", func() {
		report, exitCode, text := scan(map[string]string{
			"pkg/handlers/routes.ts": coveredImportPrelude + "import { h } from \"@acme/handlers\";\napp.get(\"/x\", h);\n",
		})

		expectIncompleteNaming(report, exitCode, text, "pkg/handlers/routes.ts", "@acme/handlers")
	})

	It("red: reads incomplete when the unresolved import sits in the file that declares a handler another file registers", func() {
		report, exitCode, text := scan(map[string]string{
			"pkg/handlers/users.ts":  "import { g } from \"pkg/util/g\";\nexport async function h(req: unknown, res: unknown): Promise<void> {\n  console.log(req, res, g);\n}\n",
			"pkg/handlers/routes.ts": coveredImportPrelude + "import { h } from \"./users\";\napp.get(\"/x\", h);\n",
		})

		expectIncompleteNaming(report, exitCode, text, "pkg/handlers/users.ts", "pkg/util/g")
	})

	It("red: names the file and the specifier of every unresolved import, one cause each", func() {
		report, exitCode, text := scan(map[string]string{
			"pkg/util/other.ts": "import { o } from \"pkg/util/o\";\nexport const other = o;\n",
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { g } from \"pkg/util/g\";\nimport { other } from \"../util/other\";\n", "  console.log(g, other);\n"),
		})

		Expect(unresolvedGaps(report)).To(ConsistOf(
			And(HaveField("Path", "pkg/handlers/h.ts"), HaveField("Message", ContainSubstring("pkg/util/g"))),
			And(HaveField("Path", "pkg/util/other.ts"), HaveField("Message", ContainSubstring("pkg/util/o"))),
		), "%+v", report.ProjectCoverage)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(exitCode).To(Equal(3), "stdout: %.600s", text)
	})

	It("red, a known limit: a package no package.json on the chain declares reads incomplete, though it may be installed as someone else's dependency", func() {
		report, exitCode, text := scanWithManifest(manifest(`,"dependencies":{"left-pad-types":"1.0.0"}`), map[string]string{
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { g } from \"left-pad\";\n", "  console.log(g);\n"),
		})

		expectIncompleteNaming(report, exitCode, text, "pkg/handlers/h.ts", "left-pad")
	})

	It("red: a package declared only by a package.json that is not on the importing file's chain reads incomplete", func() {
		report, exitCode, text := scan(map[string]string{
			"pkg/other/package.json": `{"dependencies":{"left-pad":"1.0.0"}}`,
			"pkg/handlers/h.ts":      coveredImportHandlerFile("import { g } from \"left-pad\";\n", "  console.log(g);\n"),
		})

		expectIncompleteNaming(report, exitCode, text, "pkg/handlers/h.ts", "left-pad")
	})

	DescribeTable("pin: stays complete for an import that is established",
		func(packageJSON, moduleLines string) {
			report, exitCode, _ := scanWithManifest(packageJSON, map[string]string{
				"pkg/handlers/h.ts": coveredImportHandlerFile(moduleLines, "  console.log(g);\n"),
			})

			expectComplete(report, exitCode)
		},
		Entry("a dependency", manifest(`,"dependencies":{"left-pad":"1.0.0"}`), "import { g } from \"left-pad\";\n"),
		Entry("a devDependency", manifestWith(`,"left-pad":"1.0.0"`, ""), "import { g } from \"left-pad\";\n"),
		Entry("a peerDependency", manifest(`,"peerDependencies":{"left-pad":"1.0.0"}`), "import { g } from \"left-pad\";\n"),
		Entry("an optionalDependency", manifest(`,"optionalDependencies":{"left-pad":"1.0.0"}`), "import { g } from \"left-pad\";\n"),
		Entry("a subpath of a declared package", manifest(`,"dependencies":{"left-pad":"1.0.0"}`), "import { g } from \"left-pad/lib/g\";\n"),
		Entry("a scoped dependency", manifest(`,"dependencies":{"@acme/util":"1.0.0"}`), "import { g } from \"@acme/util\";\n"),
		Entry("a subpath of a scoped dependency", manifest(`,"dependencies":{"@acme/util":"1.0.0"}`), "import { g } from \"@acme/util/lib/g\";\n"),
		Entry("a package whose types are declared as @types/<name>", manifestWith(`,"@types/left-pad":"1.0.0"`, ""), "import { g } from \"left-pad\";\n"),
		Entry("a required dependency", manifest(`,"dependencies":{"left-pad":"1.0.0"}`), "const g = require(\"left-pad\");\n"),
		Entry("a node: built-in", manifest(""), "import { sep as g } from \"node:path\";\n"),
		Entry("a built-in without the prefix", manifest(""), "import { sep as g } from \"path\";\n"),
		Entry("a built-in subpath", manifest(""), "import { posix as g } from \"path/posix\";\n"),
		Entry("a bun: built-in", manifest(""), "import { Database as g } from \"bun:sqlite\";\n"),
	)

	It("pin: a package declared by a package.json above the importing file, but below the root, stays complete", func() {
		report, exitCode, _ := scan(map[string]string{
			"pkg/handlers/package.json": `{"dependencies":{"left-pad":"1.0.0"}}`,
			"pkg/handlers/h.ts":         coveredImportHandlerFile("import { g } from \"left-pad\";\n", "  console.log(g);\n"),
		})

		expectComplete(report, exitCode)
	})

	It("pin: an unresolved import in a file the handler does not reach leaves the search as it was", func() {
		report, exitCode, _ := scan(map[string]string{
			"pkg/util/unrelated.ts": "import { g } from \"pkg/util/g\";\nexport const unrelated = g;\n",
			"pkg/handlers/h.ts":     coveredImportHandlerFile("", "  console.log(1);\n"),
		})

		expectComplete(report, exitCode)
	})

	DescribeTable("pin: an unresolved type-only import leaves the search complete, because it carries no call",
		func(moduleLines string) {
			report, exitCode, _ := scan(map[string]string{
				"pkg/handlers/h.ts": coveredImportHandlerFile(moduleLines, "  console.log(1);\n"),
			})

			expectComplete(report, exitCode)
		},
		Entry("import type", "import type { G } from \"pkg/util/g\";\nexport type { G };\n"),
		Entry("import type with a default", "import type G from \"pkg/util/g\";\nexport type { G };\n"),
		Entry("export type from", "export type { G } from \"pkg/util/g\";\n"),
		Entry("export type star", "export type * from \"pkg/util/g\";\n"),
		Entry("every specifier marked type", "import { type G } from \"pkg/util/g\";\nexport type { G };\n"),
	)

	It("pin: a relative import that resolves is followed and stays complete", func() {
		report, exitCode, _ := scan(map[string]string{
			"pkg/util/g.ts":     "export const g = 1;\n",
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { g } from \"../util/g\";\n", "  console.log(g);\n"),
		})

		expectComplete(report, exitCode)
	})

	It("red: the layer finding of a handler that calls the data layer directly is kept beside the new cause", func() {
		report, exitCode, text := scan(map[string]string{
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { g } from \"pkg/util/g\";\n", "  await prisma.user.findMany();\n  console.log(g);\n"),
		})

		Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"), "%+v", report.ProjectChanges)
		expectIncompleteNaming(report, exitCode, text, "pkg/handlers/h.ts", "pkg/util/g")
	})

	It("pin: a layer violation is reported as it was, whatever the import says (#1260 leaves architecture.layer_violation alone)", func() {
		withImport, _, _ := scan(map[string]string{
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { g } from \"pkg/util/g\";\nimport { Name } from \"../db/d\";\n", "  console.log(g, Name);\n"),
		})
		withoutImport, _, _ := scan(map[string]string{
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { Name } from \"../db/d\";\n", "  console.log(Name);\n"),
		})

		Expect(projectChangeRuleIDs(withoutImport.ProjectChanges)).To(HaveKey("architecture.layer_violation"), "%+v", withoutImport.ProjectChanges)
		Expect(projectChangeRuleIDs(withImport.ProjectChanges)).To(Equal(projectChangeRuleIDs(withoutImport.ProjectChanges)), "with: %+v without: %+v", withImport.ProjectChanges, withoutImport.ProjectChanges)
	})
})
