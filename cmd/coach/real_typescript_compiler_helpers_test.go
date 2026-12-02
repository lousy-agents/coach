package main

import (
	"fmt"
	"path/filepath"
	"runtime"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// skipWithoutRealTypeScriptCompiler skips the current spec when this
// repository's own installed js/semantics TypeScript compiler, which the
// real-backend specs copy into their fixtures, is unavailable.
func skipWithoutRealTypeScriptCompiler() {
	if reason := ensureRealTypeScriptCompilerAvailable(); reason != "" {
		Skip(reason)
	}
}

func npmArchName() string {
	return tstestutil.NPMArch()
}

func ensureRealTypeScriptCompilerAvailable() string {
	return tstestutil.EnsureTypeScriptCompilerAvailable()
}

func realTypescriptVersion() string {
	return tstestutil.TypeScriptVersion()
}

func installRealTypescriptCompiler(repo string, includeNativePackage bool) string {
	return tstestutil.InstallTypeScriptCompiler(repo, includeNativePackage)
}

// breakCompilerExportSubpath removes subpath from packageDir/package.json's exports map: a resolved compiler whose package.json no
// longer declares one of the "./unstable/*" exports the analyzer's loadCompiler requires. The tree it leaves is one of the variants
// of the published compiler that the build for stubs accepts, so the spec runs that build.
func breakCompilerExportSubpath(packageDir, subpath string) {
	GinkgoHelper()
	Expect(subpath).To(Equal(tstestutil.VariantExportSubpath), "only the recorded variant is accepted")
	Expect(tstestutil.RemoveCompilerExport(packageDir, subpath)).To(Succeed())
	useStubCompilers()
}

// repointCompilerExportSubpath makes packageDir/package.json's exports map name target for subpath: a pruned compiler whose
// exports entry still names a file that was removed, as distinct from breakCompilerExportSubpath, which removes the entry.
func repointCompilerExportSubpath(packageDir, subpath, target string) {
	GinkgoHelper()
	Expect(subpath).To(Equal(tstestutil.VariantExportSubpath), "only the recorded variant is accepted")
	Expect(target).To(Equal(tstestutil.VariantBrokenExportTarget), "only the recorded variant is accepted")
	Expect(tstestutil.RepointCompilerExport(packageDir, subpath, target)).To(Succeed())
	useStubCompilers()
}

// makeNativeExecutableUnloadable deletes the platform package's executable, leaving the package present at the right version.
func makeNativeExecutableUnloadable(nativeDir string) {
	GinkgoHelper()
	Expect(tstestutil.RemoveNativeExecutable(nativeDir)).To(Succeed())
	useStubCompilers()
}

func nativeTypescriptPackageLookupName() string {
	return fmt.Sprintf("@typescript/typescript-%s-%s", runtime.GOOS, npmArchName())
}

func writeInstalledNativeTypescript(repo, version string) {
	writeInstalledNativeTypescriptUnder(repo, ".", version)
}

// miseCompilerOf is the directories of the compiler and of its native package in the toolchain's staged mise install, which a
// spec edits to give a scan a compiler that is not the published package.
func miseCompilerOf(toolchain tsToolchain) (compilerDir, nativeDir string) {
	modules := filepath.Join(toolchain.home, "mise-data", "installs", "npm-typescript", realTypescriptVersion(), "node_modules")
	return filepath.Join(modules, "typescript"), filepath.Join(modules, "@typescript", fmt.Sprintf("typescript-%s-%s", runtime.GOOS, npmArchName()))
}

// runInToolchain runs a baseline scan in the toolchain's environment.
func runInToolchain(toolchain tsToolchain) func(repo string, args ...string) ([]byte, []byte, int) {
	return func(repo string, args ...string) ([]byte, []byte, int) {
		return toolchain.run(repo, append([]string{"--baseline"}, args...)...)
	}
}
