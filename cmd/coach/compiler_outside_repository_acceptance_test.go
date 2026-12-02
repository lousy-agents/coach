//go:build unix

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Coach runs a TypeScript compiler only from a mise-managed install or from the project's own node_modules/typescript, and
// only when that path, with every link on it followed, is inside the repository's real path. A link that leads out of the
// repository is refused with a named cause and the compiler is not started (#1199).
var _ = Describe("a compiler that a link leads outside the repository to is never run (#1199)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	const policy = `{"schema_version":"1","roots":["%s"],"layers":[{"name":"src","prefixes":["src"]}],"forbidden_imports":[]}` + "\n"

	// outsideProject is a directory outside any repository that holds a package.json that declares the supported compiler and
	// an installed compiler whose entry point leaves a marker when it runs.
	outsideProject := func() (dir, marker string) {
		GinkgoHelper()
		dir, err := os.MkdirTemp("", "coach-outside-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, dir)
		Expect(os.WriteFile(filepath.Join(dir, "package.json"), []byte(tsRealCompilerPackageJSON(realTypescriptVersion())), 0o644)).To(Succeed())
		installRealTypescriptCompiler(dir, true)
		marker = filepath.Join(dir, "marker")
		entry := filepath.Join(dir, "node_modules", "typescript", "dist", "api", "sync", "api.js")
		Expect(os.WriteFile(entry, []byte(`require("fs").writeFileSync(`+strconv.Quote(marker)+`, "ran"); throw new Error("not a compiler");`), 0o644)).To(Succeed())
		return dir, marker
	}

	insideRepo := func(roots string) string {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
			"tsconfig.json": `{"include":["src"]}`,
			"src/a.ts":      "export const a = 1;\n",
			"project.json":  fmt.Sprintf(policy, roots),
		})
		return repo
	}

	runAll := func(repo string, mode string) (output string, exitCode int) {
		GinkgoHelper()
		args := []string{"--" + mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json"}
		if mode == "check-project" {
			args = []string{"--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript"}
		}
		if mode == "check-project" {
			args = append(args, "--format=json")
		}
		stdout, stderr, exitCode := newTSToolchain(false).run(repo, args...)
		return string(stdout) + string(stderr), exitCode
	}

	refused := func(mode string, link func(repo, outside string)) {
		GinkgoHelper()
		outside, marker := outsideProject()
		repo := insideRepo(".")
		link(repo, outside)

		output, exitCode := runAll(repo, mode)

		if mode == "check-project" {
			Expect(output).NotTo(MatchRegexp(`"status":\s*"ready`), "the project is not ready on a compiler outside the repository: %.600s", output)
		} else {
			Expect(exitCode).NotTo(BeZero(), "a compiler outside the repository is an unavailable compiler: %.400s", output)
		}
		Expect(output).To(ContainSubstring("does not follow a link out of the repository"), "the refusal is named: %.600s", output)
		Expect(marker).NotTo(BeAnExistingFile(), "the outside compiler must not have run")
	}

	nodeModulesLink := func(repo, outside string) {
		GinkgoHelper()
		Expect(os.Symlink(filepath.Join(outside, "node_modules"), filepath.Join(repo, "node_modules"))).To(Succeed())
	}
	typescriptLink := func(repo, outside string) {
		GinkgoHelper()
		Expect(os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755)).To(Succeed())
		Expect(os.Symlink(filepath.Join(outside, "node_modules", "typescript"), filepath.Join(repo, "node_modules", "typescript"))).To(Succeed())
	}
	entryLink := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		entry := filepath.Join(repo, "node_modules", "typescript", "dist", "api", "sync", "api.js")
		Expect(os.Remove(entry)).To(Succeed())
		Expect(os.Symlink(filepath.Join(outside, "node_modules", "typescript", "dist", "api", "sync", "api.js"), entry)).To(Succeed())
	}
	packageJSONLink := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		manifest := filepath.Join(repo, "node_modules", "typescript", "package.json")
		Expect(os.Remove(manifest)).To(Succeed())
		Expect(os.Symlink(filepath.Join(outside, "node_modules", "typescript", "package.json"), manifest)).To(Succeed())
	}
	relativeLink := func(repo, outside string) {
		GinkgoHelper()
		up, err := filepath.Rel(repo, outside)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Symlink(filepath.Join(up, "node_modules"), filepath.Join(repo, "node_modules"))).To(Succeed())
	}

	DescribeTable("refused with a named cause, whichever mode asks for the compiler",
		func(mode string, link func(repo, outside string)) { refused(mode, link) },
		Entry("--baseline, node_modules is a link out", "baseline", nodeModulesLink),
		Entry("--worktree, node_modules is a link out", "worktree", nodeModulesLink),
		Entry("--check-project, node_modules is a link out", "check-project", nodeModulesLink),
		Entry("--baseline, node_modules/typescript is a link out", "baseline", typescriptLink),
		Entry("--worktree, node_modules/typescript is a link out", "worktree", typescriptLink),
		Entry("--check-project, node_modules/typescript is a link out", "check-project", typescriptLink),
		Entry("--baseline, the compiler's entry point is a link out", "baseline", entryLink),
		Entry("--worktree, the compiler's entry point is a link out", "worktree", entryLink),
		Entry("--check-project, the compiler's entry point is a link out", "check-project", entryLink),
		Entry("--baseline, the compiler's package.json is a link out", "baseline", packageJSONLink),
		Entry("--check-project, the compiler's package.json is a link out", "check-project", packageJSONLink),
		Entry("--baseline, a link whose target is written with ..", "baseline", relativeLink),
		Entry("--check-project, a link whose target is written with ..", "check-project", relativeLink),
	)

	DescribeTable("a policy root that is a link out is refused, and nothing under it is read",
		func(mode string) {
			outside, marker := outsideProject()
			repo := insideRepo("app")
			Expect(os.Symlink(outside, filepath.Join(repo, "app"))).To(Succeed())

			output, exitCode := runAll(repo, mode)

			if mode == "check-project" {
				Expect(output).NotTo(MatchRegexp(`"status":\s*"ready`), "%.600s", output)
			} else {
				Expect(exitCode).NotTo(BeZero(), "%.400s", output)
			}
			Expect(output).To(ContainSubstring("does not follow a link out of the repository"), "the refusal is named: %.600s", output)
			Expect(marker).NotTo(BeAnExistingFile(), "the outside compiler must not have run")
		},
		Entry("--baseline", "baseline"),
		Entry("--worktree", "worktree"),
		Entry("--check-project", "check-project"),
	)

	It("still uses a compiler whose node_modules/typescript is a link to a directory inside the repository", func() {
		repo := insideRepo(".")
		installRealTypescriptCompiler(repo, true)
		Expect(os.Rename(filepath.Join(repo, "node_modules", "typescript"), filepath.Join(repo, "store-typescript"))).To(Succeed())
		Expect(os.Symlink(filepath.Join(repo, "store-typescript"), filepath.Join(repo, "node_modules", "typescript"))).To(Succeed())

		output, exitCode := runAll(repo, "worktree")

		Expect(output).NotTo(ContainSubstring("does not follow a link out of the repository"))
		Expect(exitCode).To(BeZero(), "%.400s", output)
	})
})
