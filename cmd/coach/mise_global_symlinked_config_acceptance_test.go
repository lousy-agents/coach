//go:build unix

package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// A user's global mise config is the user's own file, and a dotfiles manager (stow, chezmoi) makes it a symlink into a
// repository of the user's dotfiles. The snapshot boundary is for files a checkout supplies, so it does not apply to it:
// the config is followed to the file it names, which is still read as a regular file of bounded size (#1178).
var _ = Describe("A global mise pin of TypeScript that lives behind a symlink is still honoured (#1178)", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	symlinkGlobalConfigIntoDotfiles := func(toolchain tsToolchain) {
		GinkgoHelper()
		config := filepath.Join(toolchain.home, "mise-config", "config.toml")
		pin, err := os.ReadFile(config)
		Expect(err).NotTo(HaveOccurred())
		target := filepath.Join(toolchain.home, "dotfiles", "mise", "config.toml")
		Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
		Expect(os.WriteFile(target, pin, 0o644)).To(Succeed())
		Expect(os.Remove(config)).To(Succeed())
		Expect(os.Symlink(target, config)).To(Succeed())
	}

	It("resolves the compiler from the mise_global origin when ~/.config/mise/config.toml is a symlink into dotfiles", func() {
		toolchain := newTSToolchain(true)
		symlinkGlobalConfigIntoDotfiles(toolchain)
		repo := nextScaffoldRepo(nextRootsPolicy, nil)

		stdout, stderr, exitCode := toolchain.run(repo, "--baseline", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectProvenance).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
		Expect(report.ProjectProvenance.Runtime.CompilerOrigin).To(Equal("mise_global"))
		Expect(report.ProjectProvenance.Runtime.CompilerVersion).To(Equal(tstestutil.TypeScriptVersion()))
	})
})
