package tstoolchain

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/compilerstubs"
	"os"
	"path/filepath"
	"testing"
)

// The sources that a caller has not given mean that nothing is accepted, never that anything is.
func TestCompilerSourcesThatAcceptNothingRefuseEveryCompiler(t *testing.T) {
	compilerDir := writeFakeCompilerInstall(t, t.TempDir(), NewestSupportedTypescriptVersion())
	nativeDir := nativePackageDirNextTo(compilerDir)
	version := NewestSupportedTypescriptVersion()

	sources := map[string]DigestSource{
		"no source at all":            nil,
		"a source with no digest":     func(string, string) []string { return nil },
		"a source with an empty list": func(string, string) []string { return []string{} },
	}
	for name, digests := range sources {
		if verifiedAgainst(digests, compilerDir, nativeDir, version) {
			t.Errorf("%s accepted the stub that is accepted when its digest is given", name)
		}
		candidate := ClassifyCandidate(digests, OriginProject, func() (string, bool) { return compilerDir, true })
		if candidate.Class != ClassNotPublished {
			t.Errorf("%s: class %q, want %q", name, candidate.Class, ClassNotPublished)
		}
	}
	if !verifiedAgainst(compilerstubs.Digests, compilerDir, nativeDir, version) {
		t.Fatal("the control is wrong: the stub is not accepted by the digests of the stub")
	}
}

func TestADigestSourceOfOtherPackagesRefusesTheCompiler(t *testing.T) {
	compilerDir := writeFakeCompilerInstall(t, t.TempDir(), NewestSupportedTypescriptVersion())
	other := func(name, version string) []string {
		return []string{filepath.Base(os.TempDir())}
	}

	if verifiedAgainst(other, compilerDir, nativePackageDirNextTo(compilerDir), NewestSupportedTypescriptVersion()) {
		t.Error("a digest that is not the tree's was accepted")
	}
}
