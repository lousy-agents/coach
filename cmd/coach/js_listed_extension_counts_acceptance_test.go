package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The per-extension counts of the JavaScript-listed cause (#1065): one diagnostic per root says how many JavaScript
// files the project lists, and project_coverage.counts says how many of each extension, so a reader can tell a stray
// .cjs config from a JavaScript-heavy source tree. The counts are summed over the roots and a key is absent when its
// count is zero. A JavaScript file named like a test is not classified as a test by sourcescope, so it counts under both scopes.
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
		files := map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/x.ts":      "export const X = 1;\n",
			"src/a.js":      "module.exports = 1;\n",
			"src/a.test.js": "module.exports = 2;\n",
		}

		DescribeTable("is counted under either scope, because the test classifier names TypeScript files only (sourcescope pins src/app.test.js as not a test)",
			func(scope []string) {
				counts, messages := scan(files, scope...)

				Expect(messages).To(ConsistOf("2 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"))
				Expect(counts).To(HaveKeyWithValue("listed_js_files", 2))
			},
			Entry("under the default scope", []string(nil)),
			Entry("under --scope all", []string{"--scope", "all"}),
		)
	})
})
