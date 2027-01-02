package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

var _ = Describe("coach scans with either supported TypeScript version (TSV-3, TSV-5, TSV-9)", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	project := func(declared string) string {
		repo := newTempGitRepo()
		commitRealTSLayerFixture(repo, declared)
		commitFile(repo, ".gitignore", "node_modules\n")
		return repo
	}
	scan := func(repo string) (string, int) {
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=text", "--no-interactive")
		return string(stdout) + string(stderr), exitCode
	}

	DescribeTable("TSV-5: a project on either version completes a scan that names the version and its origin",
		func(version string) {
			repo := project(version)
			tstestutil.InstallTypeScriptCompilerVersion(repo, version)

			output, exitCode := scan(repo)

			Expect(exitCode).To(Equal(0), output)
			Expect(output).To(ContainSubstring("compiler: " + version + " (project)"))
			Expect(output).NotTo(ContainSubstring("project_compiler_version_differs"))
		},
		Entry("7.0.2", "7.0.2"),
		Entry("7.1.2", "7.1.2"),
	)

	// scanWithGlobalPin runs the scan on a host whose only compiler outside the project is a global mise pin of version.
	scanWithGlobalPin := func(repo, version string) (string, int) {
		GinkgoHelper()
		tools := newTSToolchain(true)
		Expect(os.RemoveAll(filepath.Join(tools.home, "mise-data", "installs"))).To(Succeed())
		Expect(os.Remove(filepath.Join(tools.home, "mise-config", "config.toml"))).To(Succeed())
		tstestutil.StageGlobalMiseTypeScriptVersion(filepath.Join(tools.home, "mise-data"), filepath.Join(tools.home, "mise-config"), version)
		stdout, stderr, exitCode := tools.run(repo, "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive")
		return string(stdout) + string(stderr), exitCode
	}

	DescribeTable("TSV-5: a mise compiler of either version completes a scan that names the version and its origin",
		func(version string) {
			output, exitCode := scanWithGlobalPin(project(version), version)

			Expect(exitCode).To(Equal(0), output)
			Expect(output).To(ContainSubstring("compiler: " + version + " (mise_global)"))
		},
		Entry("7.0.2", "7.0.2"),
		Entry("7.1.2", "7.1.2"),
	)

	It("TSV-5: roots with different installed versions are a version conflict", func() {
		repo := newTempGitRepo()
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["a","b"]}`+"\n")
		for root, version := range map[string]string{"a": "7.0.2", "b": "7.1.2"} {
			commitFile(repo, root+"/package.json", fmt.Sprintf(`{"name":%q,"version":"1.0.0","devDependencies":{"typescript":%q}}`+"\n", root, version))
			commitFile(repo, root+"/tsconfig.json", `{"compilerOptions":{}}`+"\n")
			tstestutil.InstallTypeScriptCompilerVersion(filepath.Join(repo, root), version)
		}

		output, exitCode := scan(repo)

		Expect(exitCode).To(Equal(2), output)
		Expect(output).To(ContainSubstring("typescript_version_conflict"))
	})

	It("TSV-9: a supported mise compiler that scans a project holding another version names both", func() {
		repo := project("7.0.3")
		writeInstalledTypescript(repo, "7.0.3")

		output, exitCode := scanWithGlobalPin(repo, "7.1.2")

		Expect(exitCode).To(Equal(0), output)
		Expect(output).To(ContainSubstring("7.0.3"))
		Expect(output).To(ContainSubstring("compiler: 7.1.2 (mise_global)"))
	})

	DescribeTable("TSV-5: a scan with a version the project does not declare says so and names both",
		func(declared, installed string) {
			repo := project(declared)
			tstestutil.InstallTypeScriptCompilerVersion(repo, installed)

			output, exitCode := scan(repo)
			Expect(exitCode).To(Equal(0), output)
			Expect(output).To(ContainSubstring(fmt.Sprintf("This project declares TypeScript %s; Coach analysed with TypeScript %s", declared, installed)))

			_, text := checkProjectBothFormats(repo, writeStubNodeScript("v24.9.9")+string(os.PathListSeparator)+pathExcludingToolchain(), "--project-config", "project.json")
			Expect(text).To(ContainSubstring(fmt.Sprintf("compiler_declaration_mismatch (declared_version=%s found_version=%s", declared, installed)))
		},
		Entry("a range that excludes the installed 7.1.2", "~7.0.2", "7.1.2"),
		Entry("a range that excludes the installed 7.0.2", "^7.1.0", "7.0.2"),
	)

	It("TSV-3: the printed command and rerun line yield a report", func() {
		repo := project("^5")
		tools := newTSToolchain(true)
		Expect(os.RemoveAll(filepath.Join(tools.home, "mise-data", "installs"))).To(Succeed())
		Expect(os.Remove(filepath.Join(tools.home, "mise-config", "config.toml"))).To(Succeed())

		_, stderr, exitCode := tools.run(repo, "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		command := regexp.MustCompile(`mise use -g npm:typescript@(\S+)`).FindStringSubmatch(string(stderr))
		Expect(command).To(HaveLen(2), "stderr: %s", stderr)
		Expect(command[1]).To(Equal("7.1.2"), "a range that admits neither gets the newest")
		tstestutil.StageGlobalMiseTypeScriptVersion(filepath.Join(tools.home, "mise-data"), filepath.Join(tools.home, "mise-config"), command[1])

		stdout, stderr, exitCode := tools.run(repo, "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("compiler: 7.1.2 (mise_global)"))
		Expect(string(stdout)).To(ContainSubstring("This project declares TypeScript ^5; Coach analysed with TypeScript 7.1.2"))
	})

	DescribeTable("TSV-9: any other version is refused, and nothing from it runs",
		func(version string) {
			repo := project(version)
			marker := filepath.Join(GinkgoT().TempDir(), "ran")
			writeInstalledTypescript(repo, version)
			writeInstalledNativeTypescript(repo, version)
			writeWorktreeFile(repo, "node_modules/typescript/package.json", fmt.Sprintf(`{"name":"typescript","version":%q,"exports":{"./unstable/sync":"./run.mjs","./sync":"./run.mjs"}}`+"\n", version))
			writeWorktreeFile(repo, "node_modules/typescript/run.mjs", fmt.Sprintf("import { writeFileSync } from \"node:fs\"; writeFileSync(%q, \"ran\");\n", marker))

			output, exitCode := scan(repo)

			Expect(exitCode).To(Equal(2), output)
			Expect(output).To(ContainSubstring("7.0.2 or 7.1.2"))
			Expect(marker).NotTo(BeAnExistingFile())
		},
		Entry("6.0.3", "6.0.3"),
		Entry("7.0.3", "7.0.3"),
		Entry("7.1.1-rc", "7.1.1-rc"),
		Entry("7.1.3", "7.1.3"),
		Entry("7.2.0-dev", "7.2.0-dev"),
	)
})
