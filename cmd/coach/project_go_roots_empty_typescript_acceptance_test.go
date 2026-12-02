package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A policy that names no language runs the Go analysis. On a TypeScript tree its roots hold no Go module, and
// project_roots_empty has to say what the roots do hold and how to analyse it, or the first run ends at a Go-only cause.
var _ = Describe("project_roots_empty names the TypeScript a Go analysis found in roots with no Go module", func() {
	const (
		noModule = "the policy's roots [.] hold no Go module: no go.mod sits at or under them"
		nextStep = ", which the Go project analysis does not read: run with --project-language typescript, or set \"language\": \"typescript\" in the policy"
		closing  = "; roots_seen=0, files_seen=0; the Go project analysis saw nothing"
	)

	typeScriptTreeUnder := func(root string, files map[string]string) string {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"app","private":true,"devDependencies":{"typescript":"7.0.2"}}`+"\n")
		for name, content := range files {
			commitFile(repo, name, content)
		}
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["`+root+`"]}`+"\n")
		return repo
	}

	typeScriptTree := func(files map[string]string) string {
		GinkgoHelper()
		return typeScriptTreeUnder(".", files)
	}

	messageFor := func(repo string) string {
		GinkgoHelper()
		stdout, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--no-interactive", "--format=json")
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stderr: %s", stderr)
		diagnostic, named := rootsEmptyDiagnostic(report.ProjectCoverage)
		Expect(named).To(BeTrue(), "coverage diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		return diagnostic.Message
	}

	It("names the tsconfig.json and gives the next step, on the first screen, when no --project-language is given", func() {
		repo := typeScriptTree(map[string]string{
			"tsconfig.json": `{"compilerOptions":{"strict":true},"include":["src"]}` + "\n",
			"src/index.ts":  "export const x = 1;\n",
		})
		want := noModule + "; the roots hold a TypeScript project (tsconfig.json)" + nextStep + closing

		Expect(messageFor(repo)).To(Equal(want))
		text, _, _ := runCoachCodesignalBaselineRaw(repo, "--no-interactive")
		Expect(strings.SplitN(string(text), "\n\n", 2)[0]).To(ContainSubstring("cause: project_roots_empty: " + want))
	})

	It("names a TypeScript source file when the roots hold no tsconfig.json", func() {
		repo := typeScriptTree(map[string]string{"src/index.ts": "export const x = 1;\n"})

		Expect(messageFor(repo)).To(Equal(noModule + "; the roots hold TypeScript source (src/index.ts)" + nextStep + closing))
	})

	It("names nothing for TypeScript that sits only under node_modules or a dot-prefixed directory", func() {
		repo := typeScriptTree(map[string]string{
			"node_modules/dep/tsconfig.json": "{}\n",
			"node_modules/dep/index.ts":      "export const dep = 1;\n",
			".tools/gen.ts":                  "export const gen = 1;\n",
		})

		Expect(messageFor(repo)).To(Equal(noModule + closing))
	})

	DescribeTable("names nothing for a declaration file, which the TypeScript analysis does not count as source",
		func(name string) {
			repo := typeScriptTree(map[string]string{name: "export declare const x: number;\n"})

			Expect(messageFor(repo)).To(Equal(noModule + closing))
		},
		Entry("a .d.ts file", "src/x.d.ts"),
		Entry("a .d.mts file", "types/a.d.mts"),
		Entry("a .d.cts file", "types/a.d.cts"),
	)

	It("names TypeScript in a policy root whose own name starts with a dot, which the analysis reads", func() {
		repo := typeScriptTreeUnder(".tools", map[string]string{".tools/a.ts": "export const a = 1;\n"})

		Expect(messageFor(repo)).To(Equal("the policy's roots [.tools] hold no Go module: no go.mod sits at or under them; the roots hold TypeScript source (.tools/a.ts)" + nextStep + closing))
	})

	It("names the TypeScript after the remedy for a go.mod above the roots, as what the roots hold", func() {
		repo := typeScriptTreeUnder("pkg", map[string]string{"go.mod": goModuleFile, "pkg/a.ts": "export const a = 1;\n"})

		Expect(messageFor(repo)).To(Equal("the policy's roots [pkg] hold no Go module: no go.mod sits at or under them, and a go.mod sits above them (go.mod): " +
			"a root inside that module is not read: Coach reads a Go root only when a module sits at or under it, so name the module's directory as the root in the policy; " +
			"adding a go.mod at or under [pkg] changes the Go build, because go.mod is the Go build's file; the roots hold TypeScript source (pkg/a.ts)" + nextStep + closing))
	})

	It("keeps exit 0 under the default flags and exits 3 with --fail-on-incomplete-coverage, as for any incomplete coverage", func() {
		repo := typeScriptTree(map[string]string{"tsconfig.json": "{}\n", "src/index.ts": "export const x = 1;\n"})

		_, _, defaultExit := runCoachCodesignalBaselineRaw(repo, "--no-interactive")
		_, _, strictExit := runCoachCodesignalBaselineRaw(repo, "--no-interactive", "--fail-on-incomplete-coverage")

		Expect(defaultExit).To(Equal(0))
		Expect(strictExit).To(Equal(3))
	})
})
