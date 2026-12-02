//go:build unix

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// repositoryWithLinkedRoot commits a TypeScript policy whose root is a directory, then replaces that directory with a link to
// target in the working tree.
func repositoryWithLinkedRoot(target string) string {
	GinkgoHelper()
	repo := newTempGitRepo()
	commitFiles(repo, map[string]string{
		"package.json":             tsRealCompilerPackageJSON(realTypescriptVersion()),
		"tsconfig.json":            `{"include":["app/src"]}`,
		".lousy-agents/coach.json": `{"schema_version":"1","language":"typescript","roots":["app"],"layers":[{"name":"src","prefixes":["app/src"]}],"forbidden_imports":[]}` + "\n",
		"app/placeholder":          "replaced by a link\n",
	})
	Expect(os.Remove(filepath.Join(repo, "app", "placeholder"))).To(Succeed())
	Expect(os.Remove(filepath.Join(repo, "app"))).To(Succeed())
	Expect(os.Symlink(target, filepath.Join(repo, "app"))).To(Succeed())
	return repo
}

// Coach runs a TypeScript compiler only from a mise-managed install or from the project's own node_modules/typescript, and
// only when that path, with every link on it followed, is inside the repository's real path. A link that leads out of the
// repository is refused with a named cause and the compiler is not started (#1199).
var _ = Describe("a compiler that a link leads outside the repository to is never run (#1199)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	const policy = `{"schema_version":"1","roots":["%s"],"layers":[{"name":"src","prefixes":["src"]}],"forbidden_imports":[]}` + "\n"

	nativeName := fmt.Sprintf("typescript-%s-%s", runtime.GOOS, tstestutil.NPMArch())

	// outsideProject is a directory outside any repository that holds a package.json that declares the supported compiler and an
	// installed compiler whose entry point, and whose native executable, leave a marker when they run. The compiler is an ES
	// module package, so the entry point is one too.
	outsideProject := func() (dir, marker string) {
		GinkgoHelper()
		dir, err := os.MkdirTemp("", "coach-outside-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, dir)
		Expect(os.WriteFile(filepath.Join(dir, "package.json"), []byte(tsRealCompilerPackageJSON(realTypescriptVersion())), 0o644)).To(Succeed())
		installRealTypescriptCompiler(dir, true)
		marker = filepath.Join(dir, "marker")
		entry := filepath.Join(dir, "node_modules", "typescript", "dist", "api", "sync", "api.js")
		Expect(os.WriteFile(entry, []byte(`import { writeFileSync } from "node:fs"; writeFileSync(`+strconv.Quote(marker)+`, "ran"); throw new Error("not a compiler");`), 0o644)).To(Succeed())
		native := filepath.Join(dir, "node_modules", "@typescript", nativeName, "lib", "tsc")
		Expect(os.WriteFile(native, []byte("#!/bin/sh\necho ran > "+marker+"\nexit 1\n"), 0o755)).To(Succeed())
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

	refused := func(mode, named string, link func(repo, outside string)) {
		GinkgoHelper()
		outside, marker := outsideProject()
		repo := insideRepo(".")
		link(repo, outside)

		output, exitCode := runAll(repo, mode)

		Expect(marker).NotTo(BeAnExistingFile(), "the outside compiler ran: %.400s", output)
		if mode == "check-project" {
			Expect(output).NotTo(MatchRegexp(`"status":\s*"ready`), "the project is not ready on a compiler outside the repository: %.600s", output)
		} else {
			Expect(exitCode).NotTo(BeZero(), "a compiler outside the repository is an unavailable compiler: %.400s", output)
		}
		Expect(output).To(ContainSubstring("does not follow a link out of the repository"), "the refusal is named: %.600s", output)
		if named != "" {
			Expect(output).To(ContainSubstring("and "+named+" leads outside it"), "the link is named: %.600s", output)
		}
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

	// storeLink puts a copy of the compiler inside the repository, where node_modules/typescript links to it, and calls tamper on
	// the store's directory, whose own entries are then what the compiler is made of.
	storeLink := func(tamper func(storeRoot, outside string)) func(repo, outside string) {
		return func(repo, outside string) {
			GinkgoHelper()
			store := filepath.Join(repo, "store")
			installRealTypescriptCompiler(store, true)
			Expect(os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755)).To(Succeed())
			Expect(os.Symlink(filepath.Join(store, "node_modules", "typescript"), filepath.Join(repo, "node_modules", "typescript"))).To(Succeed())
			tamper(store, outside)
		}
	}
	insideEntryLinksOut := storeLink(func(store, outside string) {
		entry := filepath.Join(store, "node_modules", "typescript", "dist", "api", "sync", "api.js")
		Expect(os.Remove(entry)).To(Succeed())
		Expect(os.Symlink(filepath.Join(outside, "node_modules", "typescript", "dist", "api", "sync", "api.js"), entry)).To(Succeed())
	})
	insideNativeLinksOut := storeLink(func(store, outside string) {
		native := filepath.Join(store, "node_modules", "@typescript", nativeName, "lib", "tsc")
		Expect(os.Remove(native)).To(Succeed())
		Expect(os.Symlink(filepath.Join(outside, "node_modules", "@typescript", nativeName, "lib", "tsc"), native)).To(Succeed())
	})

	DescribeTable("refused with a named cause, whichever mode asks for the compiler",
		func(mode, named string, link func(repo, outside string)) { refused(mode, named, link) },
		Entry("--baseline, a link at the first level below the root", "baseline", "node_modules", nodeModulesLink),
		Entry("--worktree, a link at the first level below the root", "worktree", "node_modules", nodeModulesLink),
		Entry("--check-project, a link at the first level below the root", "check-project", "node_modules", nodeModulesLink),
		Entry("--baseline, a link at the second level", "baseline", "node_modules/typescript", typescriptLink),
		Entry("--worktree, a link at the second level", "worktree", "node_modules/typescript", typescriptLink),
		Entry("--check-project, a link at the second level", "check-project", "node_modules/typescript", typescriptLink),
		Entry("--baseline, a link at the entry file", "baseline", "", entryLink),
		Entry("--worktree, a link at the entry file", "worktree", "", entryLink),
		Entry("--check-project, a link at the entry file", "check-project", "", entryLink),
		Entry("--baseline, a link at the package manifest", "baseline", "", packageJSONLink),
		Entry("--check-project, a link at the package manifest", "check-project", "", packageJSONLink),
		Entry("--baseline, a link whose target is written with a parent step", "baseline", "node_modules", relativeLink),
		Entry("--check-project, a link whose target is written with a parent step", "check-project", "node_modules", relativeLink),
		Entry("--baseline, an entry file inside an in-repository target is a link out", "baseline", "", insideEntryLinksOut),
		Entry("--worktree, an entry file inside an in-repository target is a link out", "worktree", "", insideEntryLinksOut),
		Entry("--check-project, an entry file inside an in-repository target is a link out", "check-project", "", insideEntryLinksOut),
		Entry("--baseline, a native executable inside an in-repository target is a link out", "baseline", "", insideNativeLinksOut),
		Entry("--worktree, a native executable inside an in-repository target is a link out", "worktree", "", insideNativeLinksOut),
		Entry("--check-project, a native executable inside an in-repository target is a link out", "check-project", "", insideNativeLinksOut),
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
	// With a compiler of another origin to fall back to, the refusal is still said: in the scan's diagnostics and, for
	// --check-project, as a warning, so a project whose own compiler was not run never reads as an ordinary one.
	It("says that the project's compiler was not run when mise supplies one instead", func() {
		outside, marker := outsideProject()
		repo := insideRepo(".")
		nodeModulesLink(repo, outside)

		stdout, stderr, exitCode := newTSToolchain(true).run(repo, "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")
		checked, _, _ := newTSToolchain(true).run(repo, "--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		Expect(marker).NotTo(BeAnExistingFile())
		report := decodeCoachReport(stdout)
		Expect(report.ProjectProvenance).NotTo(BeNil(), "stdout: %.300s stderr: %s", stdout, stderr)
		Expect(report.ProjectProvenance.Runtime.CompilerOrigin).To(Equal("mise_global"))
		Expect(exitCode).To(BeZero(), "stderr: %s", stderr)
		var said []string
		for _, diagnostic := range report.Diagnostics {
			if diagnostic.Kind == "project_compiler_not_run" {
				said = append(said, diagnostic.Message)
			}
		}
		Expect(said).To(HaveLen(1), "%+v", report.Diagnostics)
		Expect(said[0]).To(ContainSubstring("node_modules leads outside the repository, so Coach did not run it"))
		Expect(string(checked)).To(MatchRegexp(`"code":\s*"project_compiler_not_run"`), "%.600s", checked)
	})
	// The plain command, with nothing but a committed policy: it is all a repository can ask of a scan, and it starts no program
	// from outside the repository and does not wait on one.
	It("starts nothing from outside the repository on a plain scan of a committed policy, and returns promptly with the named cause", func() {
		outside, marker := outsideProject()
		repo := repositoryWithLinkedRoot(outside)

		run := runUntrusted(repo, "codesignal", "--baseline")

		Expect(run.timedOut).To(BeFalse(), "the scan did not return within %s", untrustedReadLimit)
		Expect(marker).NotTo(BeAnExistingFile(), "something outside the repository ran")
		Expect(run.exitCode).NotTo(BeZero(), "stdout: %.300s stderr: %.300s", run.stdout, run.stderr)
		Expect(string(run.stderr) + string(run.stdout)).To(ContainSubstring("does not follow a link out of the repository"))
	})
})
