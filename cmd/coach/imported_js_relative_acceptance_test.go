package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A relative import that resolves on disk to a JavaScript file under the roots counts that file as imported, whatever
// the tsconfig says (#1180(b)). Standard relative resolution only: no baseUrl, paths or package exports.
//
// Rows labelled "red" fail before the change; rows labelled "guard" pass before and after it.
var _ = Describe("A relative import of a first-party JavaScript file counts it as imported whatever the tsconfig says", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const allowJsOff = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","strict":true,"target":"es2022"},"include":["src"]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(repo string, extra ...string) scanOutcome {
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, extra...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
	}
	counts := func(outcome scanOutcome) map[string]int {
		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		ExpectWithOffset(1, coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
		return coverage.Counts
	}

	It("red: a project that lists no JavaScript and has allowJs off is incomplete and exits 3 when a file imports one", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJsOff,
			"src/index.ts":  "import { legacy } from \"./legacy.js\";\nexport const value: number = legacy();\n",
			"src/legacy.js": "export function legacy() { return 1; }\n",
		})

		outcome := scan(repo)
		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage

		Expect(counts(outcome)).To(HaveKeyWithValue("imported_js_files", 1))
		Expect(coverage.Complete).To(BeFalse())
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		Expect(jsListedMessages(coverage.Diagnostics)).To(HaveLen(1))
	})

	It("guard: a JavaScript file nothing imports leaves the scan complete", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJsOff,
			"src/index.ts":  "export const value: number = 1;\n",
			"src/unused.js": "export const unused = 1;\n",
		})

		outcome := scan(repo)

		Expect(jsListedMessages(decodeCoachReport(outcome.stdout).ProjectCoverage.Diagnostics)).To(BeEmpty())
		Expect(decodeCoachReport(outcome.stdout).ProjectCoverage.Complete).To(BeTrue())
		Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
	})

	It("guard: a type-only import of a JavaScript file leaves the scan complete", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJsOff,
			"src/index.ts":  "import type { Legacy } from \"./legacy\";\nexport type Value = Legacy;\n",
			"src/legacy.js": "export const legacy = 1;\n",
		})

		outcome := scan(repo)

		Expect(jsListedMessages(decodeCoachReport(outcome.stdout).ProjectCoverage.Diagnostics)).To(BeEmpty())
		Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
	})

	It("guard: ./foo.js that resolves to foo.ts leaves the scan complete, though a foo.js sits beside it", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJsOff,
			"src/index.ts":  "import { f } from \"./foo.js\";\nexport const value: number = f;\n",
			"src/foo.ts":    "export const f = 1;\n",
			"src/foo.js":    "export const f = 1;\n",
		})

		outcome := scan(repo)

		Expect(jsListedMessages(decodeCoachReport(outcome.stdout).ProjectCoverage.Diagnostics)).To(BeEmpty())
		Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
	})

	It("guard: a JavaScript file outside the policy's roots is not counted when a file under them imports it", func() {
		repo := tsRepoWithPolicy(`{"schema_version":"1","roots":["app"]}`+"\n", map[string]string{
			"app/tsconfig.json": allowJsOff,
			"app/src/index.ts":  "import { shared } from \"../../shared/shared\";\nexport const value: number = shared;\n",
			"shared/shared.js":  "export const shared = 1;\n",
		})

		outcome := scan(repo)

		Expect(jsListedMessages(decodeCoachReport(outcome.stdout).ProjectCoverage.Diagnostics)).To(BeEmpty())
	})
})
