package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// replaceWithLink removes path, which exists, and puts a link to target in its place.
func replaceWithLink(path, target string) {
	GinkgoHelper()
	Expect(os.RemoveAll(path)).To(Succeed())
	Expect(os.Symlink(target, path)).To(Succeed())
}

// relocate moves from to to, creating its parent, and leaves a link at from that leads to the new place.
func relocate(from, to string) {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Dir(to), 0o755)).To(Succeed())
	Expect(os.Rename(from, to)).To(Succeed())
	Expect(os.Symlink(to, from)).To(Succeed())
}

var _ = Describe("the compiler's files are confined to the repository, however they are laid out (#1199)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	entryOf := func(root string) string {
		return filepath.Join(root, "node_modules", "typescript", "dist", "api", "sync", "api.js")
	}
	nativeLib := func(root string) string {
		return filepath.Join(root, "node_modules", "@typescript", outsideNativeName, "lib")
	}

	layoutOne := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		vendor := filepath.Join(repo, "vendor", "dist")
		relocate(filepath.Join(repo, "node_modules", "typescript", "dist"), vendor)
		replaceWithLink(filepath.Join(vendor, "api", "sync", "api.js"), entryOf(outside))
	}
	layoutTwo := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		last := filepath.Join(repo, "store", "b", "dist")
		middle := filepath.Join(repo, "store", "a", "dist")
		relocate(filepath.Join(repo, "node_modules", "typescript", "dist"), middle)
		Expect(os.MkdirAll(filepath.Dir(last), 0o755)).To(Succeed())
		Expect(os.Rename(middle, last)).To(Succeed())
		Expect(os.Symlink(last, middle)).To(Succeed())
		replaceWithLink(filepath.Join(last, "api"), filepath.Join(outside, "node_modules", "typescript", "dist", "api"))
	}
	layoutThree := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		store := filepath.Join(repo, "store", "lib")
		relocate(nativeLib(repo), store)
		replaceWithLink(filepath.Join(store, "tsc"), filepath.Join(nativeLib(outside), "tsc"))
	}

	run := func(repo, mode string) (output string, exitCode int) {
		GinkgoHelper()
		args := []string{"--" + mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json"}
		if mode == "check-project" {
			args = []string{"--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json"}
		}
		stdout, stderr, exitCode := newTSToolchain(false).run(repo, args...)
		return string(stdout) + string(stderr), exitCode
	}

	DescribeTable("a compiler whose files are not all inside the repository is not run, in every mode",
		func(mode string, layout func(repo, outside string)) {
			outside, marker := outsideProject()
			repo := repositoryWithPolicyRoots(".")
			layout(repo, outside)

			output, exitCode := run(repo, mode)

			Expect(marker).NotTo(BeAnExistingFile(), "something outside the repository ran: %.400s", output)
			Expect(output).To(ContainSubstring("does not follow a link out of the repository"), "%.600s", output)
			if mode == "check-project" {
				Expect(output).NotTo(MatchRegexp(`"status":\s*"ready`), "%.600s", output)
			} else {
				Expect(exitCode).NotTo(BeZero(), "%.400s", output)
			}
		},
		Entry("--baseline, layout 1", "baseline", layoutOne),
		Entry("--worktree, layout 1", "worktree", layoutOne),
		Entry("--check-project, layout 1", "check-project", layoutOne),
		Entry("--baseline, layout 2", "baseline", layoutTwo),
		Entry("--worktree, layout 2", "worktree", layoutTwo),
		Entry("--check-project, layout 2", "check-project", layoutTwo),
		Entry("--baseline, layout 3", "baseline", layoutThree),
		Entry("--worktree, layout 3", "worktree", layoutThree),
		Entry("--check-project, layout 3", "check-project", layoutThree),
	)
})

// setCompilerExport rewrites where the installed compiler's package.json says one of its subpaths is.
func setCompilerExport(repo, subpath, target string) {
	GinkgoHelper()
	manifest := filepath.Join(repo, "node_modules", "typescript", "package.json")
	data, err := os.ReadFile(manifest)
	Expect(err).NotTo(HaveOccurred())
	var pkg map[string]any
	Expect(json.Unmarshal(data, &pkg)).To(Succeed())
	exports, ok := pkg["exports"].(map[string]any)
	Expect(ok).To(BeTrue(), "the installed compiler declares its exports")
	exports[subpath] = target
	rewritten, err := json.Marshal(pkg)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(manifest, rewritten, 0o644)).To(Succeed())
}

var _ = Describe("a compiler's package.json cannot name a file outside the compiler to be loaded (#1199)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	entryOf := func(root string) string {
		return filepath.Join(root, "node_modules", "typescript", "dist", "api", "sync", "api.js")
	}
	compilerOf := func(repo string) string { return filepath.Join(repo, "node_modules", "typescript") }

	shapeOne := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		replaceWithLink(filepath.Join(repo, "store.js"), entryOf(outside))
		setCompilerExport(repo, "./unstable/sync", "../../store.js")
	}
	shapeTwo := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		relative, err := filepath.Rel(compilerOf(repo), entryOf(outside))
		Expect(err).NotTo(HaveOccurred())
		setCompilerExport(repo, "./unstable/sync", relative)
	}

	DescribeTable("such a compiler is not run, in every mode",
		func(mode string, shape func(repo, outside string)) {
			outside, marker := outsideProject()
			repo := repositoryWithPolicyRoots(".")
			shape(repo, outside)
			args := []string{"--" + mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json"}
			if mode == "check-project" {
				args = []string{"--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json"}
			}

			stdout, stderr, _ := newTSToolchain(false).run(repo, args...)

			output := string(stdout) + string(stderr)
			Expect(marker).NotTo(BeAnExistingFile(), "something outside the repository ran: %.400s", output)
			if mode == "check-project" {
				Expect(output).NotTo(MatchRegexp(`"status":\s*"ready`), "%.600s", output)
			}
		},
		Entry("--baseline, shape 1", "baseline", shapeOne),
		Entry("--worktree, shape 1", "worktree", shapeOne),
		Entry("--check-project, shape 1", "check-project", shapeOne),
		Entry("--baseline, shape 2", "baseline", shapeTwo),
		Entry("--worktree, shape 2", "worktree", shapeTwo),
		Entry("--check-project, shape 2", "check-project", shapeTwo),
	)
})
