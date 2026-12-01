package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The remedies the docs name for a project that lists JavaScript (#1065) are measured here on the stock allowJs layout:
// one tsconfig.json at the root with allowJs and an include of src, TypeScript in src/ts and JavaScript in src/js. A
// remedy the docs name has a row that shows it works, and a remedy that looks plausible and does not work has a row that
// shows that, so the docs cannot send a reader to a dead end.
var _ = Describe("The remedies for a TypeScript project that lists JavaScript, on the stock allowJs layout", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const srcPolicy = `{"schema_version":"1","roots":["src/ts"]}` + "\n"
	const layerPolicy = `{"schema_version":"1","roots":["."],"layers":[{"name":"ts","prefixes":["src/ts"]},{"name":"other","prefixes":["src/other"]}]}` + "\n"
	const compiler = `"module":"commonjs","moduleResolution":"node10"`

	stock := func(tsconfig string, extra map[string]string) map[string]string {
		files := map[string]string{"tsconfig.json": tsconfig, "src/ts/a.ts": "export const A = 1;\n", "src/js/b.js": "module.exports = 1;\n"}
		for name, contents := range extra {
			files[name] = contents
		}
		return files
	}

	run := func(policy string, files map[string]string) (cause []string, complete bool, exitCode int, codes []string) {
		outcome := scanRepo(tsRepoWithPolicy(policy, files), "--fail-on-incomplete-coverage")
		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
		for _, diagnostic := range coverage.Diagnostics {
			codes = append(codes, diagnostic.Code)
		}
		return jsListedMessages(coverage.Diagnostics), coverage.Complete, outcome.exitCode, codes
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("reads incomplete as it stands: the include reaches the JavaScript directory", func() {
		cause, complete, exitCode, _ := run(rootPolicy, stock(`{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src"]}`, nil))

		Expect(cause).To(HaveLen(1))
		Expect(complete).To(BeFalse())
		Expect(exitCode).To(Equal(3))
	})

	DescribeTable("a tsconfig that does not list the JavaScript files reads complete",
		func(tsconfig string) {
			cause, complete, exitCode, codes := run(rootPolicy, stock(tsconfig, nil))

			Expect(cause).To(BeEmpty(), "%v", codes)
			Expect(complete).To(BeTrue(), "%v", codes)
			Expect(exitCode).To(Equal(0))
		},
		Entry("an include of the TypeScript directory", `{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src/ts"]}`),
		Entry("an include of the TypeScript extensions", `{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src/**/*.ts"]}`),
		Entry("an exclude of the JavaScript directory", `{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src"],"exclude":["src/js"]}`),
		Entry("allowJs turned off", `{"compilerOptions":{`+compiler+`},"include":["src"]}`),
	)

	It("is not cured by narrowing the policy's layers: the cause is a root's, whatever the layers are", func() {
		cause, complete, exitCode, _ := run(layerPolicy, stock(`{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src"]}`, nil))

		Expect(cause).To(HaveLen(1))
		Expect(complete).To(BeFalse())
		Expect(exitCode).To(Equal(3))
	})

	It("is not cured by narrowing the policy's roots to the TypeScript directory while the only tsconfig.json is above it", func() {
		cause, complete, exitCode, codes := run(srcPolicy, stock(`{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src"]}`, nil))

		Expect(cause).To(BeEmpty())
		Expect(codes).To(ContainElement("ts_no_project_config"))
		Expect(complete).To(BeFalse())
		Expect(exitCode).To(Equal(3))
	})

	It("is cured by narrowing the roots when a tsconfig.json sits under the narrowed root", func() {
		cause, complete, exitCode, codes := run(srcPolicy, stock(`{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src"]}`, map[string]string{
			"src/ts/tsconfig.json": `{"compilerOptions":{` + compiler + `}}` + "\n",
		}))

		Expect(cause).To(BeEmpty(), "%v", codes)
		Expect(complete).To(BeTrue(), "%v", codes)
		Expect(exitCode).To(Equal(0))
	})

	It("has no complete-coverage route while the tsconfig must keep listing JavaScript that sits among the TypeScript", func() {
		cause, complete, exitCode, _ := run(rootPolicy, stock(`{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src"]}`, map[string]string{
			"src/ts/legacy.js": "module.exports = 2;\n",
		}))

		Expect(cause).To(ConsistOf("2 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"))
		Expect(complete).To(BeFalse())
		Expect(exitCode).To(Equal(3))
	})

	It("is cured in a mixed directory only by a tsconfig that stops listing the JavaScript there", func() {
		cause, complete, exitCode, codes := run(rootPolicy, stock(`{"compilerOptions":{`+compiler+`,"allowJs":true},"include":["src/**/*.ts"]}`, map[string]string{
			"src/ts/legacy.js": "module.exports = 2;\n",
		}))

		Expect(cause).To(BeEmpty(), "%v", codes)
		Expect(complete).To(BeTrue(), "%v", codes)
		Expect(exitCode).To(Equal(0))
	})
})
