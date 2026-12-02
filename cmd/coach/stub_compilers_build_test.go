package main

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/compilerstubs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// Specs that install a stub compiler, or a variant of the published one, run the build that also accepts those trees (the
// coachstubcompilers tag). It is built once, into a directory of its own under the temporary directory, under a name that is not
// coach, and it says what it is when asked for its version; the build that is released never takes the tag, which
// release_build_tag_acceptance_test.go pins, and the specs that are about the published package run commandPath, which does not
// take it either.
const stubBuildName = "coach-stubcompilers"

var (
	stubBuildOnce sync.Once
	stubBuildPath string
	stubBuildDir  string
)

func stubCompilersBinary() string {
	GinkgoHelper()
	stubBuildOnce.Do(func() {
		directory, err := os.MkdirTemp("", "coach-stubcompilers-build-*")
		Expect(err).NotTo(HaveOccurred())
		stubBuildDir = directory
		stubBuildPath = filepath.Join(directory, stubBuildName)
		build := exec.Command("go", "build", "-tags", "coachstubcompilers", "-o", stubBuildPath, ".")
		output, err := build.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "building the command for stub compilers: %s", output)
		version, err := exec.Command(stubBuildPath, "--version").Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.TrimSpace(string(version))).To(HaveSuffix("+stubcompilers"), "the build that accepts stubs must say so")
	})
	return stubBuildPath
}

var _ = AfterSuite(func() {
	if stubBuildDir != "" {
		_ = os.RemoveAll(stubBuildDir)
	}
})

// useStubCompilers runs the rest of the spec against the build that accepts stub compilers, and restores the released one after.
func useStubCompilers() {
	GinkgoHelper()
	if commandPath == stubBuildPath && stubBuildPath != "" {
		return
	}
	released := commandPath
	commandPath = stubCompilersBinary()
	DeferCleanup(func() { commandPath = released })
}

// writeStubInstall lays out, under root, the install of the stub compiler of version that mise leaves behind: node_modules/typescript
// and its platform package. A stub of the version Coach analyses with is accepted only by the build for stubs, so the spec that
// installs one runs it.
func writeStubInstall(root, version string) {
	GinkgoHelper()
	Expect(compilerstubs.WriteCompiler(filepath.Join(root, "node_modules", "typescript"), version)).To(Succeed())
	Expect(compilerstubs.WriteNative(filepath.Join(root, "node_modules", "@typescript", strings.TrimPrefix(compilerstubs.NativePackageName(), "@typescript/")), version)).To(Succeed())
	if version == tstoolchain.NewestSupportedTypescriptVersion() {
		useStubCompilers()
	}
}

// stubCompilerSources are the compiler sources of a spec that runs the setup in this process and installs stubs: mise as it is
// installed, and the digests of the stubs, which the build for stubs accepts in the same way.
func stubCompilerSources() tstoolchain.CompilerSources {
	return tstoolchain.CompilerSources{Locate: tstoolchain.LocateMiseTypescriptInstall, Digests: compilerstubs.Digests}
}
