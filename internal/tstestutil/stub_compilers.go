package tstestutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/compilerdigest"
)

// A stub compiler is a package that holds only its package.json. Specs that are about what is done with an installed compiler,
// and not about which compiler it is, install stubs; the build that runs them is the one that also accepts these trees
// (coachstubcompilers), and no other build does. The digests it accepts are recorded in
// internal/codesignalcli/tstoolchain/stub_compiler_digests.go from the functions below, so a stub that changes without its record
// is refused, and the specs that use it fail.

// NativePackageName is the name of the platform package of the machine that runs the specs.
func NativePackageName() string {
	return "@typescript/typescript-" + runtime.GOOS + "-" + NPMArch()
}

// StubCompilerManifest is the package.json of the stub compiler of version.
func StubCompilerManifest(version string) string {
	return fmt.Sprintf(`{"name":"typescript","version":%q}`+"\n", version)
}

// StubNativeManifest is the package.json of the stub platform package called name of version.
func StubNativeManifest(name, version string) string {
	return fmt.Sprintf(`{"name":%q,"version":%q}`+"\n", name, version)
}

// WriteStubCompiler installs the stub compiler of version at dir.
func WriteStubCompiler(dir, version string) error {
	return writeStubManifest(dir, StubCompilerManifest(version))
}

// WriteStubNative installs the stub platform package of this machine, of version, at dir.
func WriteStubNative(dir, version string) error {
	return writeStubManifest(dir, StubNativeManifest(NativePackageName(), version))
}

func writeStubManifest(dir, manifest string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0o644)
}

// StubCompilerDigest is the digest of the stub compiler of version.
func StubCompilerDigest(version string) string {
	return digestOfManifest(StubCompilerManifest(version))
}

// StubNativeDigest is the digest of the stub platform package called name of version.
func StubNativeDigest(name, version string) string {
	return digestOfManifest(StubNativeManifest(name, version))
}

func digestOfManifest(manifest string) string {
	var digest compilerdigest.Digest
	if err := digest.Add("package.json", false, strings.NewReader(manifest)); err != nil {
		panic(err)
	}
	return digest.Sum()
}

// StubDigests is the digests of the stub packages of this machine: what a unit test hands the compiler resolution when it
// installs stubs.
func StubDigests(name, version string) []string {
	switch {
	case name == "typescript":
		return []string{StubCompilerDigest(version)}
	case name == NativePackageName():
		return []string{StubNativeDigest(name, version)}
	}
	return nil
}

// The variants of the published compiler below are what a real compiler looks like once a package manager prunes it, or a
// file of it is damaged: each is one change to the published tree, so its digest is fixed, and the build that runs the specs
// accepts it (see above). The functions are shared with the generator that records the digests.
const (
	// VariantExportSubpath is the export the compiler variants change.
	VariantExportSubpath = "./unstable/fs"
	// VariantBrokenExportTarget is the file that VariantExportSubpath names in the variant with a broken export.
	VariantBrokenExportTarget = "./lib/does-not-exist.js"
)

// RemoveNativeExecutable deletes the native package's executable: the variant of the platform package that is present, at the
// right version, and cannot be loaded.
func RemoveNativeExecutable(nativeDir string) error {
	return os.Remove(filepath.Join(nativeDir, "lib", "tsc"))
}

// RemoveCompilerExport deletes the export of subpath from the compiler's package.json.
func RemoveCompilerExport(compilerDir, subpath string) error {
	return editCompilerExports(compilerDir, func(exports map[string]any) error {
		if _, has := exports[subpath]; !has {
			return fmt.Errorf("%s is not an export", subpath)
		}
		delete(exports, subpath)
		return nil
	})
}

// RepointCompilerExport makes the export of subpath name target.
func RepointCompilerExport(compilerDir, subpath, target string) error {
	return editCompilerExports(compilerDir, func(exports map[string]any) error {
		if _, has := exports[subpath]; !has {
			return fmt.Errorf("%s is not an export", subpath)
		}
		exports[subpath] = target
		return nil
	})
}

func editCompilerExports(compilerDir string, edit func(map[string]any) error) error {
	manifest := filepath.Join(compilerDir, "package.json")
	data, err := os.ReadFile(manifest)
	if err != nil {
		return err
	}
	var pkg map[string]any
	if err := json.Unmarshal(data, &pkg); err != nil {
		return err
	}
	exports, ok := pkg["exports"].(map[string]any)
	if !ok {
		return fmt.Errorf("%s has no exports map", manifest)
	}
	if err := edit(exports); err != nil {
		return err
	}
	out, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(manifest, out, 0o644)
}
