package tstoolchain

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/compilerdigest"
)

// typescriptShims are the files a package manager writes inside the compiler's own directory for the package's binaries (pnpm
// puts node_modules/.bin/tsc there), which are not part of the published package and are never run by Coach.
var typescriptShims = []string{"tsc"}

// verifiedAgainst is whether the compiler installed at compilerDir, and the native package at nativeDir, are the packages the
// source accepts for version. Both are real paths: the paths Coach then hands to the analyzer, so nothing is resolved again
// between the check and the use.
func verifiedAgainst(digests DigestSource, compilerDir, nativeDir, version string) bool {
	return matchesDigests(digests, compilerDir, "typescript", version, typescriptShims) &&
		matchesDigests(digests, nativeDir, NativeTypescriptPackageName(), version, nil)
}

// matchesDigests is whether the tree at dir has one of the digests the source gives for name@version. A version with no digest
// is not published as far as Coach knows, so it never matches.
func matchesDigests(digests DigestSource, dir, name, version string, shims []string) bool {
	if digests == nil {
		return false
	}
	accepted := digests(name, version)
	if len(accepted) == 0 {
		return false
	}
	got, err := compilerdigest.OfDirectory(dir, shims)
	if err != nil {
		return false
	}
	for _, want := range accepted {
		if got == want {
			return true
		}
	}
	return false
}
