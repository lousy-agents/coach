package main

import (
	"os"
	"path/filepath"
	"strings"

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
		Expect(message).To(ContainSubstring("narrowing does not make Coach check that code"), "the roots are the claim: %s", message)
		Expect(message).NotTo(ContainSubstring("an include of the TypeScript files"), "an include leaves an imported file in the program: %s", message)
		Expect(strings.Index(message, "narrow the policy's roots")).To(BeNumerically("<", strings.Index(message, "allowJs")), "the route that cannot break the build comes first: %s", message)
		Expect(message).To(ContainSubstring("Turning allowJs off in the tsconfig.json that reaches the file"), "%s", message)
		Expect(message).To(ContainSubstring("tsc stops copying the JavaScript into outDir"), "%s", message)
		Expect(message).To(ContainSubstring("Check first whether that tsconfig.json drives your build"), "%s", message)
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

	It("states the consequences of turning allowJs off, and leads with the routes that cannot break the build, in the remedy for an imported file", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { h } from \"./helper\";\nexport const I = h;\n",
			"src/helper.js": "exports.h = 1;\n",
		})

		coverage := decodeCoachReport(scan(repo).stdout).ProjectCoverage

		message := coverage.Diagnostics[0].Message
		Expect(message).To(ContainSubstring("a TypeScript file that imports the JavaScript then fails to compile under noImplicitAny (TS7016) unless you add a declaration file for it"), "%s", message)
	})

	It("qualifies what narrowing the roots does in the remedy for an imported file: the unevaluated imports only where a layer policy applies, and a tsconfig.json must sit under the narrowed root", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { h } from \"./helper\";\nexport const I = h;\n",
			"src/helper.js": "exports.h = 1;\n",
		})

		coverage := decodeCoachReport(scan(repo).stdout).ProjectCoverage

		message := coverage.Diagnostics[0].Message
		Expect(message).To(ContainSubstring("where a layer policy applies, imports that leave the roots are reported as not evaluated"), "with no layer policy nothing is reported: %s", message)
		Expect(message).NotTo(ContainSubstring("and imports that leave the roots are reported as not evaluated"), "%s", message)
		Expect(message).To(ContainSubstring("clears this cause only where a tsconfig.json sits under the narrowed root"), "without one the scan reports ts_no_project_config instead: %s", message)
		Expect(message).To(ContainSubstring("ts_no_project_config"), "%s", message)
	})

	It("says that checkJs goes with allowJs when the remedy for an imported file offers turning allowJs off", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { h } from \"./helper\";\nexport const I = h;\n",
			"src/helper.js": "exports.h = 1;\n",
		})

		coverage := decodeCoachReport(scan(repo).stdout).ProjectCoverage

		message := coverage.Diagnostics[0].Message
		Expect(message).To(ContainSubstring("checkJs with allowJs false is an error (TS5052)"), "%s", message)
		Expect(message).To(ContainSubstring("checkJs with allowJs absent turns allowJs on, so the file stays in the program"), "deleting allowJs and leaving checkJs on keeps the file in: %s", message)
		Expect(message).NotTo(ContainSubstring("checkJs without allowJs is an error"), "that holds only when allowJs is explicitly false: %s", message)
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

	It("counts a symlink to a JavaScript file as its own path, as tsc lists it: the link and its target imported are two", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { r } from \"./real\";\nimport { r as l } from \"./link\";\nexport const I = [r, l];\n",
			"src/real.js":   "exports.r = 1;\n",
		})
		Expect(os.Symlink("real.js", filepath.Join(repo, "src", "link.js"))).To(Succeed())
		runGitInRepo(repo, "add", "src/link.js")
		runGitInRepo(repo, "commit", "-q", "-m", "link the helper")

		outcome := scan(repo)

		Expect(countsOf(outcome)).To(HaveKeyWithValue("imported_js_files", 2), "tsc lists src/real.js and src/link.js")
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
	})

	DescribeTable("an import that leaves the declared roots is reported the same way whether the file it reaches is TypeScript or JavaScript",
		func(legacyName, legacyBody string) {
			repo := tsRepoWithPolicy(`{"schema_version":"1","roots":["app/core"],"layers":[{"name":"core","prefixes":["app/core"]},{"name":"legacy","prefixes":["app/legacy.ts"]}],"forbidden_imports":[{"from":"core","to":"legacy"}]}`+"\n", map[string]string{
				"app/core/tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["svc.ts"]}` + "\n",
				"app/core/svc.ts":        "import { l } from \"../legacy\";\nexport const S = l;\n",
				"app/" + legacyName:      legacyBody,
			})

			outcome := scan(repo)

			var kinds []string
			for _, diagnostic := range decodeCoachReport(outcome.stdout).Diagnostics {
				kinds = append(kinds, diagnostic.Kind)
			}
			Expect(kinds).To(ContainElement("project_import_unresolved"), "the edge leaves the roots and is counted, not dropped: %v", kinds)
		},
		Entry("TypeScript", "legacy.ts", "export const l = 1;\n"),
		Entry("JavaScript", "legacy.js", "exports.l = 1;\n"),
	)

	It("counts a symlink alone as one path", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{
			"tsconfig.json": allowJSInclude,
			"src/index.ts":  "import { r } from \"./link\";\nexport const I = r;\n",
			"src/real.js":   "exports.r = 1;\n",
		})
		Expect(os.Symlink("real.js", filepath.Join(repo, "src", "link.js"))).To(Succeed())
		runGitInRepo(repo, "add", "src/link.js")
		runGitInRepo(repo, "commit", "-q", "-m", "link the helper")

		outcome := scan(repo)

		Expect(countsOf(outcome)).To(HaveKeyWithValue("imported_js_files", 1), "only src/link.js is imported")
	})
})
