package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const npmExtendsBareConfig = `{"extends":"@team/shared-config/tsconfig.base.json","include":["src"]}` + "\n"

const npmExtendsChainLeafConfig = `{"extends":"./base.json","include":["src"]}` + "\n"

const npmExtendsChainBaseConfig = `{"extends":"@tsconfig/node20/tsconfig.json"}` + "\n"

const npmExtendsNodeModulesPathConfig = `{"extends":"./node_modules/@team/shared/tsconfig.json","include":["src"]}` + "\n"

const npmExtendsRelativeMissingConfig = `{"extends":"./missing-base.json","include":["src"]}` + "\n"

// A tsconfig that extends a package reaches into node_modules, which Coach does not read. The
// scan said "File '@vue/tsconfig/tsconfig.dom.json' not found.", which a user answers by checking a path that exists, so the
// message names the cause instead. A configuration that was not read leaves the project's settings incomplete, so the scan
// stays incomplete and exits 3 under the flag; no row here asks for a complete reading.
var _ = Describe("A tsconfig that extends an npm package names that cause (release scope: the create-vite Vue and Svelte templates)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("a scaffold's config that extends a package says the package is not read, not that a file is not found",
		func(scaffold npmExtendsScaffold) {
			repo := scaffoldRepo(scaffold.template, viteRootsPolicy, nil)

			stdout, stderr, exitCode := tsBaselineWithFlag(repo)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			message, found := configDiagnosticMessage(report.ProjectCoverage.Diagnostics, scaffold.config)
			Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
			Expect(message).To(ContainSubstring(scaffold.config + " extends '" + scaffold.specifier + "', which is in an npm package."))
			Expect(message).To(ContainSubstring("Coach does not read node_modules, so that configuration was not read and this project's settings are incomplete."))
			Expect(message).NotTo(ContainSubstring("committed tree"), "the sentence holds under --worktree too")
			Expect(message).NotTo(ContainSubstring("not found"), "the raw compiler text blames a path that exists")
			Expect(report.ProjectCoverage.Complete).To(BeFalse())
			Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
		}, npmExtendsScaffoldEntries())

	It("names the cause for a package that is absent from the repository, whatever its name", func() {
		repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
			"tsconfig.json": npmExtendsBareConfig,
			"src/index.ts":  "export const value = 1;\n",
		})

		stdout, stderr, exitCode := tsBaselineWithFlag(repo)

		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		message, found := configDiagnosticMessage(report.ProjectCoverage.Diagnostics, "tsconfig.json")
		Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		Expect(message).To(ContainSubstring("tsconfig.json extends '@team/shared-config/tsconfig.base.json', which is in an npm package."))
		Expect(message).NotTo(ContainSubstring("not found"))
		Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
	})

	It("names the cause when the package is extended through a relative base, and names the config that extends it", func() {
		repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
			"tsconfig.json": npmExtendsChainLeafConfig,
			"base.json":     npmExtendsChainBaseConfig,
			"src/index.ts":  "export const value = 1;\n",
		})

		stdout, _, exitCode := tsBaselineWithFlag(repo)

		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		message, found := configDiagnosticMessage(report.ProjectCoverage.Diagnostics, "tsconfig.json")
		Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		Expect(message).To(ContainSubstring("base.json extends '@tsconfig/node20/tsconfig.json', which is in an npm package."))
		Expect(message).NotTo(ContainSubstring("not found"))
		Expect(exitCode).To(Equal(3))
	})

	It("names the cause when the extends is a relative path into node_modules", func() {
		repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
			"tsconfig.json": npmExtendsNodeModulesPathConfig,
			"src/index.ts":  "export const value = 1;\n",
		})

		stdout, _, exitCode := tsBaselineWithFlag(repo)

		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		message, found := configDiagnosticMessage(report.ProjectCoverage.Diagnostics, "tsconfig.json")
		Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		Expect(message).To(ContainSubstring("tsconfig.json extends './node_modules/@team/shared/tsconfig.json', which is in an npm package."))
		Expect(message).NotTo(ContainSubstring("Cannot read file"))
		Expect(exitCode).To(Equal(3))
	})

	It("names the cause under --worktree too, without saying which tree Coach reads", func() {
		repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
			"tsconfig.json": npmExtendsBareConfig,
			"src/index.ts":  "export const value = 1;\n",
		})

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, "codesignal", "--worktree", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
		message, found := configDiagnosticMessage(report.ProjectCoverage.Diagnostics, "tsconfig.json")
		Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		Expect(message).To(ContainSubstring("which is in an npm package. Coach does not read node_modules, so that configuration was not read"))
		Expect(message).NotTo(ContainSubstring("committed tree"), "under --worktree the scan reads uncommitted files: %s", message)
		Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
	})

	DescribeTable("names the cause for a relative path into node_modules written without an extension",
		func(spec string) {
			repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
				"tsconfig.json": `{"extends":"` + spec + `","include":["src"]}` + "\n",
				"src/index.ts":  "export const value = 1;\n",
			})

			stdout, _, exitCode := tsBaselineWithFlag(repo)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			message, found := configDiagnosticMessage(report.ProjectCoverage.Diagnostics, "tsconfig.json")
			Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
			Expect(message).To(ContainSubstring("tsconfig.json extends '" + spec + "', which is in an npm package."))
			Expect(message).NotTo(ContainSubstring("not found"))
			Expect(exitCode).To(Equal(3))
		},
		Entry("a file without .json", "./node_modules/@x/p/tsconfig"),
		Entry("a package directory", "./node_modules/@x/p"),
	)

	It("does not say a project analysed anything when one project of a references layout analysed nothing", func() {
		repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
			"tsconfig.json":   `{"files":[],"references":[{"path":"./a"},{"path":"./b"}]}` + "\n",
			"a/tsconfig.json": `{"extends":"@team/shared-config/tsconfig.base.json","include":["src"]}` + "\n",
			"b/tsconfig.json": `{"include":["src"]}` + "\n",
			"b/src/index.ts":  "export const value = 1;\n",
		})

		stdout, _, exitCode := tsBaselineWithFlag(repo)

		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		var messages []string
		for _, diagnostic := range report.ProjectCoverage.Diagnostics {
			if diagnostic.Code == "ts_config_diagnostic" && diagnostic.Path == "a/tsconfig.json" {
				messages = append(messages, diagnostic.Message)
			}
		}
		Expect(messages).To(ContainElement(And(
			ContainSubstring("a/tsconfig.json extends '@team/shared-config/tsconfig.base.json', which is in an npm package."),
			ContainSubstring("The project analysis read 1 file, using only the settings Coach could read."),
		)), "a count for the whole scan, not for project a: %v", messages)
		Expect(strings.Join(messages, " ")).NotTo(ContainSubstring("project rules ran"), "project a analysed nothing")
		Expect(exitCode).To(Equal(3))
	})

	It("states the project analysis's own count under --base, the one project_coverage reports", func() {
		repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
			"tsconfig.json": npmExtendsBareConfig,
			"src/index.ts":  "export const value = 1;\n",
			"src/other.ts":  "export const other = 2;\n",
		})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "src/added.ts", "export const added = 3;\n")

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--project-config", ".lousy-agents/coach.json", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
		message, found := configDiagnosticMessage(report.ProjectCoverage.Diagnostics, "tsconfig.json")
		Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		Expect(message).To(ContainSubstring(fmt.Sprintf("The project analysis read %d files, using only the settings Coach could read.", report.ProjectCoverage.Counts["files_analyzed"])),
			"the number is the project analysis's, which project_coverage reports: %s", message)
		Expect(message).NotTo(ContainSubstring("The scan analysed"), "%s", message)
		Expect(exitCode).To(Equal(3), "stderr: %s", stderr)
	})

	It("says the same thing in the text report, where a person reads it", func() {
		repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
			"tsconfig.json": npmExtendsBareConfig,
			"src/index.ts":  "export const value = 1;\n",
		})

		stdout, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript", "--no-interactive")

		text := string(stdout) + string(stderr)
		Expect(text).To(ContainSubstring("extends '@team/shared-config/tsconfig.base.json', which is in an npm package."))
		Expect(text).NotTo(ContainSubstring("not found"))
	})

	It("keeps the compiler's own message for a relative extends whose file is missing", func() {
		repo := tsRepoWithPolicy(viteRootsPolicy, map[string]string{
			"tsconfig.json": npmExtendsRelativeMissingConfig,
			"src/index.ts":  "export const value = 1;\n",
		})

		stdout, _, _ := tsBaselineWithFlag(repo)

		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		message, found := configDiagnosticMessage(report.ProjectCoverage.Diagnostics, "tsconfig.json")
		Expect(found).To(BeTrue(), "diagnostics: %+v", report.ProjectCoverage.Diagnostics)
		Expect(message).To(ContainSubstring("Cannot read file 'missing-base.json'."))
		Expect(message).NotTo(ContainSubstring("npm package"))
	})
})
