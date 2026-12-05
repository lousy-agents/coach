package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A TypeScript file the program analyses that imports a JavaScript file, such as vite.config.ts importing
// tailwind.config.js, makes coverage incomplete, and the cause names the JavaScript file and the file that imports it
// (#1180(b) follow-up).
//
// Rows labelled "red" fail before the change; rows labelled "pin" assert behaviour that already holds and stay green.
// The importer-form assertions are pins on wording: they pass on the code as it stands and fail against a mutant that
// changes the wording or drops the three-importer cap.
var _ = Describe("A configuration file that imports a JavaScript file reads incomplete and names both files", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const allowJsOff = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","strict":true,"target":"es2022"},"include":["src","vite.config.ts"]}` + "\n"
	const allowJsOn = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","strict":true,"target":"es2022","allowJs":true},"include":["src"]}` + "\n"
	const viteConfig = "import tailwind from \"./tailwind.config.js\";\nexport default { plugins: [tailwind] };\n"
	const tailwindConfig = "export default { content: [\"./src/**/*.ts\"] };\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(repo string, extra ...string) scanOutcome {
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, extra...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
	}
	javaScriptCauses := func(outcome scanOutcome) []string {
		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		ExpectWithOffset(1, coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
		var messages []string
		for _, diagnostic := range coverage.Diagnostics {
			if string(diagnostic.Code) == jsListedNotAnalysedCode {
				messages = append(messages, diagnostic.Message)
			}
		}
		return messages
	}
	unlistedSourceCauses := func(outcome scanOutcome) []string {
		var messages []string
		for _, diagnostic := range decodeCoachReport(outcome.stdout).ProjectCoverage.Diagnostics {
			if string(diagnostic.Code) == "project_root_sources_unlisted" {
				messages = append(messages, diagnostic.Message)
			}
		}
		return messages
	}
	configRepo := func(tsconfig string, files map[string]string) string {
		all := map[string]string{"tsconfig.json": tsconfig, "src/index.ts": "export const value: number = 1;\n"}
		for name, contents := range files {
			all[name] = contents
		}
		return tsRepoWithPolicy(rootPolicy, all)
	}

	It("red: names the JavaScript file and the analysed file that imports it, and exits 3", func() {
		repo := configRepo(allowJsOff, map[string]string{"vite.config.ts": viteConfig, "tailwind.config.js": tailwindConfig})

		outcome := scan(repo)
		causes := javaScriptCauses(outcome)

		Expect(causes).To(HaveLen(1))
		Expect(causes[0]).To(ContainSubstring("tailwind.config.js (imported by vite.config.ts)"))
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
	})

	It("pin: names three importers in full and counts the rest, as the docs promise", func() {
		repo := configRepo(allowJsOff, map[string]string{
			"src/a.ts":      "import { shared } from \"./shared.js\";\nexport const a: number = shared();\n",
			"src/b.ts":      "import { shared } from \"./shared.js\";\nexport const b: number = shared();\n",
			"src/c.ts":      "import { shared } from \"./shared.js\";\nexport const c: number = shared();\n",
			"src/d.ts":      "import { shared } from \"./shared.js\";\nexport const d: number = shared();\n",
			"src/shared.js": "export function shared() { return 1; }\n",
		})

		causes := javaScriptCauses(scan(repo))

		Expect(causes).To(HaveLen(1))
		Expect(causes[0]).To(ContainSubstring("src/shared.js (imported by src/a.ts, src/b.ts, src/c.ts and 1 more)"))
	})

	It("pin: converting the JavaScript file to TypeScript and listing it in the tsconfig's include leaves the scan complete", func() {
		repo := configRepo(strings.Replace(allowJsOff, `"vite.config.ts"]`, `"vite.config.ts","tailwind.config.ts"]`, 1), map[string]string{
			"vite.config.ts":     strings.ReplaceAll(viteConfig, "tailwind.config.js", "tailwind.config"),
			"tailwind.config.ts": tailwindConfig,
		})

		outcome := scan(repo)

		Expect(javaScriptCauses(outcome)).To(BeEmpty())
		Expect(decodeCoachReport(outcome.stdout).ProjectCoverage.Complete).To(BeTrue(), "diagnostics: %+v", decodeCoachReport(outcome.stdout).ProjectCoverage.Diagnostics)
		Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
	})

	It("pin: converting the JavaScript file to TypeScript without listing it replaces the JavaScript cause with an unlisted-source cause that names it", func() {
		repo := configRepo(allowJsOff, map[string]string{
			"vite.config.ts":     strings.ReplaceAll(viteConfig, "tailwind.config.js", "tailwind.config"),
			"tailwind.config.ts": tailwindConfig,
		})

		outcome := scan(repo)

		Expect(javaScriptCauses(outcome)).To(BeEmpty())
		Expect(unlistedSourceCauses(outcome)).To(ConsistOf(ContainSubstring("tailwind.config.ts")))
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
	})

	It("pin: leaving the importing file out of the tsconfig's include replaces the JavaScript cause with an unlisted-source cause that names it", func() {
		repo := configRepo(strings.Replace(allowJsOff, `"include":["src","vite.config.ts"]`, `"include":["src"]`, 1), map[string]string{
			"vite.config.ts":     viteConfig,
			"tailwind.config.js": tailwindConfig,
		})

		outcome := scan(repo)

		Expect(javaScriptCauses(outcome)).To(BeEmpty())
		Expect(unlistedSourceCauses(outcome)).To(ConsistOf(ContainSubstring("vite.config.ts")))
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
	})

	DescribeTable("pin: a test file that imports a JavaScript file makes production scope incomplete, whatever allowJs says",
		func(tsconfig string) {
			repo := configRepo(tsconfig, map[string]string{
				"src/a.test.ts":      "import { helper } from \"../fixtures/helper.js\";\nexport const value: number = helper();\n",
				"fixtures/helper.js": "export function helper() { return 1; }\n",
			})

			outcome := scan(repo, "--scope", "production")
			causes := javaScriptCauses(outcome)

			Expect(causes).To(HaveLen(1))
			Expect(causes[0]).To(ContainSubstring("fixtures/helper.js (imported by src/a.test.ts)"))
			Expect(decodeCoachReport(outcome.stdout).ProjectCoverage.Counts).To(HaveKeyWithValue("imported_js_files", 1))
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		},
		Entry("allowJs off", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","strict":true,"target":"es2022"},"include":["src"]}`+"\n"),
		Entry("allowJs on", allowJsOn),
	)
})
