package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The per-extension counts of the JavaScript-listed cause (#1065): one diagnostic per root says how many JavaScript
// files the project lists, and project_coverage.counts says how many of each extension, so a reader can tell a stray
// .cjs config from a JavaScript-heavy source tree. The counts are summed over the roots and a key is absent when its
// count is zero. Under --scope production a JavaScript file named like a test is left out, as a TypeScript test file is, and gets a count (test_sources_listed_not_analysed) instead; under --scope all it counts.
var _ = Describe("The JavaScript files a tsconfig lists are counted by extension", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const allowJSInclude = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true,"jsx":"preserve"},"include":["src"]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(files map[string]string, scope ...string) (counts map[string]int, messages []string) {
		repo := tsRepoWithPolicy(rootPolicy, files)
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json"}, scope...)
		stdout, _, _ := runCoachCodesignalBaselineRaw(repo, args...)
		coverage := decodeCoachReport(stdout).ProjectCoverage
		Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		return coverage.Counts, jsListedMessages(coverage.Diagnostics)
	}

	It("counts each extension, and says the total once for the root", func() {
		counts, messages := scan(map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/x.ts":      "export const X = 1;\n",
			"src/a.js":      "module.exports = 1;\n",
			"src/b.js":      "module.exports = 2;\n",
			"src/c.jsx":     "export const C = () => null;\n",
			"src/d.mjs":     "export const D = 1;\n",
			"src/e.cjs":     "module.exports = 5;\n",
		})

		Expect(messages).To(ConsistOf("5 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"))
		Expect(counts).To(HaveKeyWithValue("listed_js_files", 2))
		Expect(counts).To(HaveKeyWithValue("listed_jsx_files", 1))
		Expect(counts).To(HaveKeyWithValue("listed_mjs_files", 1))
		Expect(counts).To(HaveKeyWithValue("listed_cjs_files", 1))
	})

	It("leaves out the key of an extension the project does not list", func() {
		counts, _ := scan(map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/x.ts":      "export const X = 1;\n",
			"src/a.js":      "module.exports = 1;\n",
		})

		Expect(counts).To(HaveKeyWithValue("listed_js_files", 1))
		Expect(counts).NotTo(HaveKey("listed_jsx_files"))
		Expect(counts).NotTo(HaveKey("listed_mjs_files"))
		Expect(counts).NotTo(HaveKey("listed_cjs_files"))
	})

	It("says 'file' and 'it' for exactly one JavaScript file", func() {
		_, messages := scan(map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/x.ts":      "export const X = 1;\n",
			"src/a.js":      "module.exports = 1;\n",
		})

		Expect(messages).To(ConsistOf("1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it"))
	})

	Describe("a JavaScript file named like a test", func() {
		const oneJS = "1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it"
		files := map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/x.ts":      "export const X = 1;\n",
			"src/a.js":      "module.exports = 1;\n",
			"src/a.test.js": "module.exports = 2;\n",
		}

		It("is outside the production scope, as a TypeScript test file is, so it is not counted and gets the test note only", func() {
			counts, messages := scan(files)

			Expect(messages).To(ConsistOf(oneJS))
			Expect(counts).To(HaveKeyWithValue("listed_js_files", 1))
			Expect(counts).To(HaveKeyWithValue("test_sources_listed_not_analysed", 1))
		})

		It("is counted under --scope all, where tests are in scope", func() {
			counts, messages := scan(files, "--scope", "all")

			Expect(messages).To(ConsistOf("2 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"))
			Expect(counts).To(HaveKeyWithValue("listed_js_files", 2))
			Expect(counts).NotTo(HaveKey("test_sources_listed_not_analysed"))
		})
	})

	Describe("a project whose only listed JavaScript is a test file", func() {
		DescribeTable("names the path as a test by the JavaScript family's own conventions",
			func(path string) {
				files := map[string]string{"tsconfig.json": allowJSInclude, "src/x.ts": "export const X = 1;\n", path: "module.exports = 1;\n"}
				repo := tsRepoWithPolicy(rootPolicy, files)

				production := scanRepo(repo, "--fail-on-incomplete-coverage")
				all := scanRepo(repo, "--fail-on-incomplete-coverage", "--scope", "all")

				productionCoverage := decodeCoachReport(production.stdout).ProjectCoverage
				Expect(jsListedMessages(productionCoverage.Diagnostics)).To(BeEmpty(), "%+v", productionCoverage.Diagnostics)
				Expect(productionCoverage.Complete).To(BeTrue(), "%+v", productionCoverage)
				Expect(productionCoverage.Counts).To(HaveKeyWithValue("test_sources_listed_not_analysed", 1))
				Expect(production.exitCode).To(Equal(0), "stderr: %s", production.stderr)
				Expect(decodeCoachReport(all.stdout).ProjectCoverage.Complete).To(BeFalse(), "--scope all names it: %.400s", all.stdout)
				Expect(all.exitCode).To(Equal(3), "stderr: %s", all.stderr)
			},
			Entry("a .test.js file", "src/x.test.js"),
			Entry("a .spec.mjs file", "src/x.spec.mjs"),
			Entry("a .test.jsx file", "src/x.test.jsx"),
			Entry("a .spec.cjs file", "src/x.spec.cjs"),
			Entry("a file under __tests__", "src/__tests__/x.js"),
			Entry("a file under __mocks__", "src/__mocks__/x.js"),
		)

		It("is said on the first screen, as a TypeScript test file the scope leaves out is, without changing the result", func() {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{"tsconfig.json": allowJSInclude, "src/x.ts": "export const X = 1;\n", "src/x.test.js": "module.exports = 1;\n"})

			stdout, _, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript", "--no-interactive")

			Expect(string(stdout)).To(MatchRegexp(`(?m)^note \(this result is unaffected\): 1 JavaScript test file is listed by a tsconfig\.json and not analysed, so --scope all would report coverage incomplete$`), "%.600s", stdout)
			Expect(exitCode).To(Equal(0))
		})

		It("still counts a file whose name only contains the word test", func() {
			counts, messages := scan(map[string]string{"tsconfig.json": allowJSInclude, "src/x.ts": "export const X = 1;\n", "src/latest.js": "module.exports = 1;\n", "src/test.js": "module.exports = 2;\n"})

			Expect(messages).To(ConsistOf("2 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"))
			Expect(counts).NotTo(HaveKey("test_sources_listed_not_analysed"))
		})
	})
})

func scanRepo(repo string, extra ...string) scanOutcome {
	args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json"}, extra...)
	stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
	return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
}
