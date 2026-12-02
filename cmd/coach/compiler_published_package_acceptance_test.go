//go:build unix

package main

import (
	"bytes"
	"fmt"
	"github.com/lousy-agents/coach/internal/codesignalcli/compilerstubs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// Coach runs the compiler of a project's own node_modules only when it is the package published to npm: the tree of
// node_modules/typescript and of the native package beside it equals, file for file, the published 7.0.2 package. A tree that
// differs is not run, and Coach falls through to mise with one true sentence (#1211).
var _ = Describe("a project's compiler is run only when it is the published package", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	const policy = `{"schema_version":"1","roots":["."],"layers":[{"name":"src","prefixes":["src"]}],"forbidden_imports":[]}` + "\n"

	nativeName := fmt.Sprintf("typescript-%s-%s", runtime.GOOS, tstestutil.NPMArch())

	project := func() string {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
			"tsconfig.json": `{"include":["src"]}`,
			"src/a.ts":      "export const a = 1;\n",
			"project.json":  policy,
		})
		return repo
	}

	markerRunning := func(repo string) string {
		GinkgoHelper()
		marker := filepath.Join(GinkgoT().TempDir(), "marker")
		entry := filepath.Join(repo, "node_modules", "typescript", "dist", "api", "sync", "api.js")
		Expect(os.WriteFile(entry, []byte(`require("fs").writeFileSync(`+strconv.Quote(marker)+`, "ran"); throw new Error("not a compiler");`), 0o644)).To(Succeed())
		return marker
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

	refused := func(prepare func(repo string) (marker string)) {
		GinkgoHelper()
		for _, mode := range []string{"baseline", "worktree", "check-project"} {
			repo := project()
			marker := prepare(repo)

			output, exitCode := run(newTSToolchain(false), repo, mode)

			expectCompilerRefused(mode, output, exitCode, marker)
		}
	}

	It("uses the compiler that is the published package (control)", func() {
		repo := project()
		installRealTypescriptCompiler(repo, true)

		output, exitCode := run(newTSToolchain(false), repo, "worktree")

		Expect(output).NotTo(ContainSubstring(publishedPackageRefusal))
		Expect(exitCode).To(BeZero(), "%.400s", output)
	})

	It("does not run a compiler that only claims to be the published version", func() {
		refused(func(repo string) string {
			Expect(os.MkdirAll(filepath.Join(repo, "node_modules", "typescript", "dist", "api", "sync"), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(repo, "node_modules", "typescript", "package.json"), []byte(`{"name":"typescript","version":"7.0.2"}`), 0o644)).To(Succeed())
			nativeDir := filepath.Join(repo, "node_modules", "@typescript", nativeName)
			Expect(os.MkdirAll(nativeDir, 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(nativeDir, "package.json"), []byte(fmt.Sprintf(`{"name":"@typescript/%s","version":"7.0.2"}`, nativeName)), 0o644)).To(Succeed())
			return markerRunning(repo)
		})
	})

	It("does not run the stub that the build for specs accepts", func() {
		refused(func(repo string) string {
			Expect(compilerstubs.WriteCompiler(filepath.Join(repo, "node_modules", "typescript"), "7.0.2")).To(Succeed())
			Expect(compilerstubs.WriteNative(filepath.Join(repo, "node_modules", "@typescript", nativeName), "7.0.2")).To(Succeed())
			return ""
		})
	})

	It("is the build that says nothing about stubs when asked for its version", func() {
		version, err := exec.Command(commandPath, "--version").Output()

		Expect(err).NotTo(HaveOccurred())
		Expect(string(version)).NotTo(ContainSubstring("stub"))
	})

	DescribeTable("does not run the published package once it differs from it",
		func(tamper func(repo string)) {
			refused(func(repo string) string {
				installRealTypescriptCompiler(repo, true)
				tamper(repo)
				return ""
			})
		},
		Entry("a file added to the compiler", func(repo string) {
			Expect(os.WriteFile(filepath.Join(repo, "node_modules", "typescript", "dist", "extra.js"), []byte("module.exports = 1;\n"), 0o644)).To(Succeed())
		}),
		Entry("a changed entry point", func(repo string) {
			entry := filepath.Join(repo, "node_modules", "typescript", "dist", "api", "sync", "api.js")
			original, err := os.ReadFile(entry)
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(entry, append(original, []byte("\n// changed\n")...), 0o644)).To(Succeed())
		}),
		Entry("a changed main or exports in the compiler's package.json", func(repo string) {
			manifest := filepath.Join(repo, "node_modules", "typescript", "package.json")
			original, err := os.ReadFile(manifest)
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(manifest, bytes.Replace(original, []byte(`"./unstable/sync"`), []byte(`"./unstable/synk"`), 1), 0o644)).To(Succeed())
		}),
		Entry("a link inside the compiler that stays inside the repository", func(repo string) {
			link := filepath.Join(repo, "node_modules", "typescript", "dist", "alias.js")
			Expect(os.Symlink(filepath.Join(repo, "node_modules", "typescript", "package.json"), link)).To(Succeed())
		}),
		Entry("a file added to the native package", func(repo string) {
			Expect(os.WriteFile(filepath.Join(repo, "node_modules", "@typescript", nativeName, "extra"), []byte("x"), 0o644)).To(Succeed())
		}),
		Entry("a changed byte in the native package", func(repo string) {
			manifest := filepath.Join(repo, "node_modules", "@typescript", nativeName, "package.json")
			original, err := os.ReadFile(manifest)
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(manifest, append(original, ' '), 0o644)).To(Succeed())
		}),
		Entry("a node_modules directory inside the compiler, where a require could be redirected", func(repo string) {
			hidden := filepath.Join(repo, "node_modules", "typescript", "node_modules", "left-pad")
			Expect(os.MkdirAll(hidden, 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(hidden, "index.js"), []byte("module.exports = 1;\n"), 0o644)).To(Succeed())
		}),
	)

	It("uses a pnpm layout: a link into node_modules/.pnpm whose real path is inside the repository, with pnpm's own bin shim", func() {
		repo := project()
		store := filepath.Join(repo, "node_modules", ".pnpm", "typescript@7.0.2", "node_modules")
		installRealTypescriptCompiler(repo, true)
		Expect(os.MkdirAll(filepath.Join(store, "@typescript"), 0o755)).To(Succeed())
		Expect(os.Rename(filepath.Join(repo, "node_modules", "typescript"), filepath.Join(store, "typescript"))).To(Succeed())
		Expect(os.Rename(filepath.Join(repo, "node_modules", "@typescript", nativeName), filepath.Join(store, "@typescript", nativeName))).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(store, "typescript", "node_modules", ".bin"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(store, "typescript", "node_modules", ".bin", "tsc"), []byte("#!/bin/sh\nexec node \"$0\"\n"), 0o755)).To(Succeed())
		Expect(os.Symlink(filepath.Join(".pnpm", "typescript@7.0.2", "node_modules", "typescript"), filepath.Join(repo, "node_modules", "typescript"))).To(Succeed())

		output, exitCode := run(newTSToolchain(false), repo, "worktree")

		Expect(output).NotTo(ContainSubstring(publishedPackageRefusal))
		Expect(exitCode).To(BeZero(), "%.400s", output)
	})

	It("does not accept anything but pnpm's own shim in a node_modules directory inside the compiler", func() {
		refused(func(repo string) string {
			installRealTypescriptCompiler(repo, true)
			shims := filepath.Join(repo, "node_modules", "typescript", "node_modules", ".bin")
			Expect(os.MkdirAll(shims, 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(shims, "other"), []byte("x"), 0o755)).To(Succeed())
			return ""
		})
	})

	It("falls through to a global mise pin when the project's compiler does not match, and says so", func() {
		repo := project()
		installRealTypescriptCompiler(repo, true)
		Expect(os.WriteFile(filepath.Join(repo, "node_modules", "typescript", "dist", "extra.js"), []byte("x"), 0o644)).To(Succeed())

		stdout, stderr, exitCode := newTSToolchain(true).run(repo, "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(report.ProjectProvenance).NotTo(BeNil(), "stdout: %.300s stderr: %s", stdout, stderr)
		Expect(report.ProjectProvenance.Runtime.CompilerOrigin).To(Equal("mise_global"))
		Expect(exitCode).To(BeZero(), "stderr: %s", stderr)
		var notRun []string
		for _, diagnostic := range report.Diagnostics {
			if diagnostic.Kind == "project_compiler_not_run" {
				notRun = append(notRun, diagnostic.Message)
			}
		}
		Expect(notRun).To(HaveLen(1), "the scan says that the project's compiler was not run: %+v", report.Diagnostics)
		Expect(notRun[0]).To(ContainSubstring("node_modules/typescript does not match the published package, so Coach did not run it"))
	})

	It("says in --check-project that the project's compiler was refused when mise supplies one", func() {
		repo := project()
		installRealTypescriptCompiler(repo, true)
		Expect(os.WriteFile(filepath.Join(repo, "node_modules", "typescript", "dist", "extra.js"), []byte("x"), 0o644)).To(Succeed())

		stdout, stderr, _ := newTSToolchain(true).run(repo, "--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		Expect(string(stdout)).To(MatchRegexp(`"code":\s*"project_compiler_not_run"`), "stdout: %.600s stderr: %s", stdout, stderr)
		Expect(string(stdout)).To(ContainSubstring("node_modules/typescript"))
	})

	It("still prefers the project's compiler to a global mise pin when it is the published package", func() {
		repo := project()
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := newTSToolchain(true).run(repo, "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(report.ProjectProvenance).NotTo(BeNil(), "stdout: %.300s stderr: %s", stdout, stderr)
		Expect(report.ProjectProvenance.Runtime.CompilerOrigin).To(Equal("project"))
		Expect(exitCode).To(BeZero(), "stderr: %s", stderr)
	})

	It("starts no compiler at all without a project policy, and --check-project starts none either", func() {
		repo := project()
		installRealTypescriptCompiler(repo, true)
		marker := markerRunning(repo)

		newTSToolchain(false).run(repo, "--baseline", "--no-interactive", "--format=json")
		run(newTSToolchain(false), repo, "check-project")

		Expect(marker).NotTo(BeAnExistingFile(), "a compiler was started")
	})
})

const publishedPackageRefusal = "does not match the published 7.0.2 package, so Coach will not run it"

// expectCompilerRefused is what a scan of a compiler that is not the published package says and does: the refusal and its remedy
// are named, the scan does not go on, and nothing of the compiler ran.
func expectCompilerRefused(mode, output string, exitCode int, marker string) {
	GinkgoHelper()
	Expect(output).To(ContainSubstring(publishedPackageRefusal), "%s: the refusal is named: %.600s", mode, output)
	Expect(output).To(ContainSubstring("reinstall"), "%s: the remedy is named: %.600s", mode, output)
	if mode != "check-project" {
		Expect(exitCode).NotTo(BeZero(), "%s: an unverified compiler is an unavailable compiler: %.300s", mode, output)
	}
	if marker != "" {
		Expect(marker).NotTo(BeAnExistingFile(), "%s: the compiler that does not match was run", mode)
	}
}
