// Package tstestutil holds helpers shared by Ginkgo acceptance tests that
// copy this repository's installed TypeScript compiler into a fixture
// worktree. Production code must not import it.
package tstestutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	. "github.com/onsi/gomega"
)

// TypeScriptVersion reads js/semantics' own installed typescript
// devDependency version directly from disk, so fixtures declaring an exact
// matching version in package.json cannot drift from the actual installed
// copy the suite copies.
func TypeScriptVersion() string {
	data, err := os.ReadFile(filepath.Join(typescriptDir(), "package.json"))
	Expect(err).NotTo(HaveOccurred())
	var manifest struct {
		Version string `json:"version"`
	}
	Expect(json.Unmarshal(data, &manifest)).To(Succeed())
	Expect(manifest.Version).NotTo(BeEmpty())
	return manifest.Version
}

// NPMArch maps Go's runtime.GOARCH to the npm/Node process.arch naming
// convention typescript's native platform package directories use (e.g.
// "amd64" -> "x64"), which differs from Go's own arch names.
func NPMArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	default:
		return runtime.GOARCH
	}
}

func repoRoot() string {
	_, thisFile, _, ok := runtime.Caller(0)
	Expect(ok).To(BeTrue(), "runtime.Caller(0) failed")
	return filepath.Join(filepath.Dir(thisFile), "..", "..")
}

// CompilerVersionEnv names the TypeScript version the specs copy into their fixtures. Unset, it is the version installed
// in js/semantics; CI sets it to run the same specs on every supported version.
const CompilerVersionEnv = "COACH_TEST_TYPESCRIPT"

// compilerModules is the node_modules directory holding the TypeScript the specs run on: js/semantics/node_modules, or the
// directory of its own that another version installs into, named for its major and minor.
func compilerModules(version string) string {
	semantics := filepath.Join(repoRoot(), "js", "semantics")
	major, rest, _ := strings.Cut(version, ".")
	minor, _, _ := strings.Cut(rest, ".")
	apart := filepath.Join(semantics, "compilers", "ts-"+major+"."+minor, "node_modules")
	if version != "" {
		if _, err := os.Stat(apart); err == nil {
			return apart
		}
	}
	return filepath.Join(semantics, "node_modules")
}

func typescriptDir() string {
	return filepath.Join(compilerModules(os.Getenv(CompilerVersionEnv)), "typescript")
}

func nativeTypescriptDir() string {
	return nativeTypescriptDirIn(compilerModules(os.Getenv(CompilerVersionEnv)))
}

func nativeTypescriptDirIn(modules string) string {
	return filepath.Join(modules, "@typescript", fmt.Sprintf("typescript-%s-%s", runtime.GOOS, NPMArch()))
}

// APIExportPrefix is what the compiler the specs run on puts before "sync" and "fs" in its export names: 7.1 dropped
// 7.0's "unstable/".
func APIExportPrefix() string {
	data, err := os.ReadFile(filepath.Join(typescriptDir(), "package.json"))
	Expect(err).NotTo(HaveOccurred())
	var manifest struct {
		Exports map[string]any `json:"exports"`
	}
	Expect(json.Unmarshal(data, &manifest)).To(Succeed())
	if _, ok := manifest.Exports["./unstable/sync"]; ok {
		return "./unstable/"
	}
	return "./"
}
