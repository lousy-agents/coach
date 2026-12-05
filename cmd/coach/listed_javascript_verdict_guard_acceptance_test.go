package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A guard, not a red row: a project that lists a JavaScript file an import reaches reads incomplete and exits 3 under the
// strict flag today, and a change to the wording of its cause shall not change that verdict.
var _ = Describe("A TypeScript project that lists a JavaScript file an import reaches stays incomplete whatever its cause says", Label("ts-project-backend"), func() {
	const stockPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const includeWithAllowJS = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":true,"strict":true,"target":"es2022"},"include":["src"]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("exits 3 under --fail-on-incomplete-coverage, reports the coverage incomplete, and keeps the listed-JavaScript cause", func() {
		repo := tsRepoWithPolicy(stockPolicy, map[string]string{
			"tsconfig.json": includeWithAllowJS,
			"src/index.ts":  "import { legacy } from \"./legacy.js\";\nexport const value: number = legacy();\n",
			"src/legacy.js": "export function legacy() { return 1; }\n",
		})

		outcome := scanRepo(repo, "--fail-on-incomplete-coverage")
		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)

		Expect(coverage.Counts["tsconfig_count"]).To(Equal(1), "the project must open, or the verdict below proves nothing")
		Expect(outcome.exitCode).To(Equal(3))
		Expect(coverage.Complete).To(BeFalse())
		var codes []string
		for _, diagnostic := range coverage.Diagnostics {
			codes = append(codes, string(diagnostic.Code))
		}
		Expect(codes).To(ContainElement(jsListedNotAnalysedCode))
	})
})
