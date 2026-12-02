// Package compilerstubs is the stand-ins for a TypeScript compiler that specs install where what they check is what is done with an
// installed compiler, and not which compiler it is: a package that holds only its package.json. The build that runs those specs
// accepts the digests of these trees (coachstubcompilers), and no other build does.
package compilerstubs

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/compilerdigest"
)

// NativePackageName is the name of the platform package of the machine that runs the specs.
func NativePackageName() string {
	return "@typescript/typescript-" + runtime.GOOS + "-" + npmArch()
}

// CompilerManifest is the package.json of the stub compiler of version.
func CompilerManifest(version string) string {
	return fmt.Sprintf(`{"name":"typescript","version":%q}`+"\n", version)
}

// NativeManifest is the package.json of the stub platform package called name of version.
func NativeManifest(name, version string) string {
	return fmt.Sprintf(`{"name":%q,"version":%q}`+"\n", name, version)
}

// WriteCompiler installs the stub compiler of version at dir.
func WriteCompiler(dir, version string) error {
	return writeStubManifest(dir, CompilerManifest(version))
}

// WriteNative installs the stub platform package of this machine, of version, at dir.
func WriteNative(dir, version string) error {
	return writeStubManifest(dir, NativeManifest(NativePackageName(), version))
}

func writeStubManifest(dir, manifest string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0o644)
}

// CompilerDigest is the digest of the stub compiler of version.
func CompilerDigest(version string) string {
	return digestOfManifest(CompilerManifest(version))
}

// NativeDigest is the digest of the stub platform package called name of version.
func NativeDigest(name, version string) string {
	return digestOfManifest(NativeManifest(name, version))
}

func digestOfManifest(manifest string) string {
	var digest compilerdigest.Digest
	if err := digest.Add("package.json", false, strings.NewReader(manifest)); err != nil {
		panic(err)
	}
	return digest.Sum()
}

// Digests is the digests of the stub packages of this machine: what a unit test hands the compiler resolution when it
// installs stubs.
func Digests(name, version string) []string {
	switch {
	case name == "typescript":
		return []string{CompilerDigest(version)}
	case name == NativePackageName():
		return []string{NativeDigest(name, version)}
	}
	return nil
}

func npmArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	}
	return runtime.GOARCH
}
