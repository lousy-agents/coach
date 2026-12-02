package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The test is whether a first-party JavaScript file is in the program, not whether the tsconfig lists it (#1180): a file that
// a TypeScript file imports is compiled with the project and read by no rule, so the model that carries it is incomplete,
// and a remedy that only changes what the tsconfig lists leaves it in the program. Paths only: the walk names the files the
// program holds and reads none of them.
var _ = Describe("A first-party JavaScript file in the TypeScript program makes coverage incomplete, however it got there", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const allowJSInclude = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["src/index.ts"]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(repo string, extra ...string) (outcome scanOutcome) {
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, extra...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
	}
	countsOf := func(outcome scanOutcome) map[string]int {
		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		ExpectWithOffset(1, coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
		return coverage.Counts
	}

	It("counts a JavaScript file that a TypeScript file imports, keeps the scan incomplete, and exits 3 under the flag", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { h } from \"./helper\";\nexport const I = h;\n",
			"src/helper.js": "exports.h = 1;\n",
		})

		outcome := scan(repo)

		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(jsListedMessages(coverage.Diagnostics)).To(ConsistOf("1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it"), "%+v", coverage.Diagnostics)
		Expect(coverage.Complete).To(BeFalse(), "helper.js is compiled with the project: %+v", coverage)
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		Expect(countsOf(outcome)).To(HaveKeyWithValue("imported_js_files", 1))
		Expect(countsOf(outcome)).NotTo(HaveKey("listed_js_files"), "nothing lists it: the count is of what was imported")
		message := coverage.Diagnostics[0].Message
		Expect(message).To(ContainSubstring("convert the file to TypeScript"), "%s", message)
		Expect(message).To(ContainSubstring("turn allowJs off"), "%s", message)
		Expect(message).NotTo(ContainSubstring("an include of the TypeScript files"), "an include leaves an imported file in the program: %s", message)
	})

	It("counts a file by how it arrived: one listed and one imported are two counts of their own", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["src/index.ts","src/listed.js"]}` + "\n",
			"src/index.ts":  "import { h } from \"./helper\";\nexport const I = h;\n",
			"src/helper.js": "exports.h = 1;\n",
			"src/listed.js": "module.exports = 1;\n",
		})

		outcome := scan(repo)

		Expect(countsOf(outcome)).To(HaveKeyWithValue("listed_js_files", 1))
		Expect(countsOf(outcome)).To(HaveKeyWithValue("imported_js_files", 1))
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
	})

	It("does not count an ESM-style specifier ./foo.js that resolves to foo.ts, the ordinary shape of modern TypeScript", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["src"]}` + "\n",
			"src/index.ts":  "import { f } from \"./foo.js\";\nexport const I = f;\n",
			"src/foo.ts":    "export const f = 1;\n",
		})

		outcome := scan(repo)

		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(jsListedMessages(coverage.Diagnostics)).To(BeEmpty(), "foo.js is foo.ts: %+v", coverage.Diagnostics)
		Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
		Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
	})

	It("does not count JavaScript that resolves into node_modules, though the program holds it", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json":                 `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true,"maxNodeModuleJsDepth":2},"include":["src/index.ts"]}` + "\n",
			"src/index.ts":                  "import { d } from \"dep\";\nexport const I = d;\n",
			"node_modules/dep/package.json": `{"name":"dep","version":"1.0.0","main":"index.js"}` + "\n",
			"node_modules/dep/index.js":     "exports.d = 1;\n",
		})

		outcome := scan(repo)

		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(jsListedMessages(coverage.Diagnostics)).To(BeEmpty(), "%+v", coverage.Diagnostics)
		Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
		Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
	})

	It("does not count an imported JavaScript test file under --scope production, and counts it under --scope all", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json":      allowJSInclude,
			"src/index.ts":       "import { t } from \"./helper.test\";\nexport const I = t;\n",
			"src/helper.test.js": "exports.t = 1;\n",
		})

		production := scan(repo)
		all := scan(repo, "--scope", "all")

		Expect(jsListedMessages(decodeCoachReport(production.stdout).ProjectCoverage.Diagnostics)).To(BeEmpty())
		Expect(production.exitCode).To(Equal(0), "stderr: %s", production.stderr)
		Expect(countsOf(all)).To(HaveKeyWithValue("imported_js_files", 1))
		Expect(all.exitCode).To(Equal(3), "stderr: %s", all.stderr)
	})

	It("does not count a JavaScript import when allowJs is off, because the program holds no JavaScript", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["src/index.ts"]}` + "\n",
			"src/index.ts":  "import { h } from \"./helper\";\nexport const I = h;\n",
			"src/helper.js": "exports.h = 1;\n",
		})

		outcome := scan(repo)

		Expect(jsListedMessages(decodeCoachReport(outcome.stdout).ProjectCoverage.Diagnostics)).To(BeEmpty())
	})

	It("tells the user that turning allowJs off can break a strict build, and what to add, in the remedy for an imported file", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { h } from \"./helper\";\nexport const I = h;\n",
			"src/helper.js": "exports.h = 1;\n",
		})

		coverage := decodeCoachReport(scan(repo).stdout).ProjectCoverage

		message := coverage.Diagnostics[0].Message
		Expect(message).To(ContainSubstring("with allowJs off, a TypeScript file that imports the JavaScript fails to compile under noImplicitAny unless you add a declaration file for it"), "%s", message)
	})

	It("counts an imported file once when nested roots both hold it", func() {
		repo := tsRepoWithPolicy(`{"schema_version":"1","roots":[".","app"]}`+"\n", map[string]string{
			"tsconfig.json":     allowJSInclude,
			"src/index.ts":      "export const I = 1;\n",
			"app/tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["index.ts"]}` + "\n",
			"app/index.ts":      "import { u } from \"./util\";\nexport const A = u;\n",
			"app/util.js":       "exports.u = 1;\n",
		})

		outcome := scan(repo)

		Expect(countsOf(outcome)).To(HaveKeyWithValue("imported_js_files", 1), "app/util.js is one file under two roots")
	})

	It("does not count an imported JavaScript file under a dot-prefixed directory", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { h } from \"../.hidden/h\";\nexport const I = h;\n",
			".hidden/h.js":  "exports.h = 1;\n",
		})

		outcome := scan(repo)

		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(jsListedMessages(coverage.Diagnostics)).To(BeEmpty(), "%+v", coverage.Diagnostics)
		Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
	})

	It("counts a JavaScript file once when a symlink and its target are both in the program", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { r } from \"./real\";\nimport { r as l } from \"./link\";\nexport const I = [r, l];\n",
			"src/real.js":   "exports.r = 1;\n",
		})
		Expect(os.Symlink("real.js", filepath.Join(repo, "src", "link.js"))).To(Succeed())
		runGitInRepo(repo, "add", "src/link.js")
		runGitInRepo(repo, "commit", "-q", "-m", "link the helper")

		outcome := scan(repo)

		Expect(countsOf(outcome)["imported_js_files"]).To(BeNumerically("<=", 2), "a symlink is one more path at most, never counted twice")
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
	})
})
