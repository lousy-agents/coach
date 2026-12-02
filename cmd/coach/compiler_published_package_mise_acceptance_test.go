//go:build unix

package main

import (
	"os"
	"path/filepath"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The compiler of a mise install is compared with the published package before it is run, as a project's own is, whichever pin
// names it: the origin is not a reason to trust the tree.
var _ = Describe("a compiler from mise is run only when it is the published package", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	const refusal = "does not match the published 7.0.2 package, so Coach will not run it"
	const policy = `{"schema_version":"1","roots":["."],"layers":[{"name":"src","prefixes":["src"]}],"forbidden_imports":[]}` + "\n"

	type pin struct {
		name       string
		projectPin bool
	}
	pins := []pin{{"a global mise pin", false}, {"a project mise.toml pin", true}}

	scanned := func(projectPin bool) (repo string, toolchain tsToolchain) {
		GinkgoHelper()
		repo = newTempGitRepo()
		commitFiles(repo, map[string]string{
			"package.json":  `{"name":"lab","private":true}` + "\n",
			"tsconfig.json": `{"include":["src"]}`,
			"src/a.ts":      "export const a = 1;\n",
			"project.json":  policy,
		})
		if projectPin {
			writeWorktreeFile(repo, "mise.toml", "[tools]\n\"npm:typescript\" = \"7.0.2\"\n")
		}
		return repo, newTSToolchain(true)
	}

	run := func(toolchain tsToolchain, repo, mode string) (output string, exitCode int) {
		GinkgoHelper()
		args := []string{"--" + mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json"}
		if mode == "check-project" {
			args = []string{"--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json"}
		}
		stdout, stderr, exitCode := toolchain.run(repo, args...)
		return string(stdout) + string(stderr), exitCode
	}

	markerInEntry := func(toolchain tsToolchain) string {
		GinkgoHelper()
		compilerDir, _ := miseCompilerOf(toolchain)
		marker := filepath.Join(GinkgoT().TempDir(), "marker")
		entry := filepath.Join(compilerDir, "dist", "api", "sync", "api.js")
		Expect(os.WriteFile(entry, []byte(`require("fs").writeFileSync(`+strconv.Quote(marker)+`, "ran"); throw new Error("not a compiler");`), 0o644)).To(Succeed())
		return marker
	}

	for _, pinned := range pins {
		pinned := pinned
		Describe("with "+pinned.name, func() {
			It("runs the compiler that is the published package (control)", func() {
				repo, toolchain := scanned(pinned.projectPin)

				output, exitCode := run(toolchain, repo, "worktree")

				Expect(output).NotTo(ContainSubstring(refusal))
				Expect(exitCode).To(BeZero(), "%.400s", output)
			})

			DescribeTable("does not run it once one byte or one file of it differs, in any mode",
				func(change func(toolchain tsToolchain), mode string) {
					repo, toolchain := scanned(pinned.projectPin)
					marker := markerInEntry(toolchain)
					change(toolchain)

					output, exitCode := run(toolchain, repo, mode)

					Expect(output).To(ContainSubstring(refusal), "the refusal is named: %.600s", output)
					if mode != "check-project" {
						Expect(exitCode).NotTo(BeZero(), "%.400s", output)
					}
					Expect(marker).NotTo(BeAnExistingFile(), "the compiler that does not match was run")
				},
				Entry("a changed byte in an executed file, --baseline", func(toolchain tsToolchain) {
					compilerDir, _ := miseCompilerOf(toolchain)
					entry := filepath.Join(compilerDir, "dist", "api", "sync", "api.js")
					original, err := os.ReadFile(entry)
					Expect(err).NotTo(HaveOccurred())
					Expect(os.WriteFile(entry, append(original, '\n'), 0o644)).To(Succeed())
				}, "baseline"),
				Entry("a changed byte in an executed file, --worktree", func(toolchain tsToolchain) {
					compilerDir, _ := miseCompilerOf(toolchain)
					entry := filepath.Join(compilerDir, "dist", "api", "sync", "api.js")
					original, err := os.ReadFile(entry)
					Expect(err).NotTo(HaveOccurred())
					Expect(os.WriteFile(entry, append(original, '\n'), 0o644)).To(Succeed())
				}, "worktree"),
				Entry("a changed byte in an executed file, --check-project", func(toolchain tsToolchain) {
					compilerDir, _ := miseCompilerOf(toolchain)
					entry := filepath.Join(compilerDir, "dist", "api", "sync", "api.js")
					original, err := os.ReadFile(entry)
					Expect(err).NotTo(HaveOccurred())
					Expect(os.WriteFile(entry, append(original, '\n'), 0o644)).To(Succeed())
				}, "check-project"),
				Entry("a file added to the compiler, --baseline", addFileToMiseCompiler, "baseline"),
				Entry("a file added to the compiler, --worktree", addFileToMiseCompiler, "worktree"),
				Entry("a file added to the compiler, --check-project", addFileToMiseCompiler, "check-project"),
				Entry("a file added to the native package, --worktree", func(toolchain tsToolchain) {
					_, nativeDir := miseCompilerOf(toolchain)
					Expect(os.WriteFile(filepath.Join(nativeDir, "extra"), []byte("x"), 0o644)).To(Succeed())
				}, "worktree"),
				Entry("a changed byte in the native package, --worktree", func(toolchain tsToolchain) {
					_, nativeDir := miseCompilerOf(toolchain)
					manifest := filepath.Join(nativeDir, "package.json")
					original, err := os.ReadFile(manifest)
					Expect(err).NotTo(HaveOccurred())
					Expect(os.WriteFile(manifest, append(original, ' '), 0o644)).To(Succeed())
				}, "worktree"),
			)
		})
	}
})

func addFileToMiseCompiler(toolchain tsToolchain) {
	GinkgoHelper()
	compilerDir, _ := miseCompilerOf(toolchain)
	Expect(os.WriteFile(filepath.Join(compilerDir, "dist", "extra.js"), []byte("module.exports = 1;\n"), 0o644)).To(Succeed())
}
