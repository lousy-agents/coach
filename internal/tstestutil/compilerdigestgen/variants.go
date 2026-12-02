package main

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/compilerstubs"
	"github.com/lousy-agents/coach/internal/tstestutil"

	"os"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/compilerdigest"
)

// stubDigestsOf is the digests that the build for specs accepts for the package key, besides the published one: the stub of the
// package, and each variant of the published tree that a spec needs.
func stubDigestsOf(key string, tarball []byte) ([]string, error) {
	name, version, _ := strings.Cut(strings.TrimPrefix(key, "@"), "@")
	if strings.HasPrefix(key, "@") {
		name = "@" + name
	}
	if name == "typescript" {
		return withVariants(compilerstubs.CompilerDigest(version), tarball, []func(string) error{
			func(dir string) error { return tstestutil.RemoveCompilerExport(dir, tstestutil.VariantExportSubpath) },
			func(dir string) error {
				return tstestutil.RepointCompilerExport(dir, tstestutil.VariantExportSubpath, tstestutil.VariantBrokenExportTarget)
			},
		})
	}
	return withVariants(compilerstubs.NativeDigest(name, version), tarball, []func(string) error{tstestutil.RemoveNativeExecutable})
}

func withVariants(stub string, tarball []byte, variants []func(dir string) error) ([]string, error) {
	accepted := []string{stub}
	for _, variant := range variants {
		digest, err := digestOfVariant(tarball, variant)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		accepted = append(accepted, digest)
	}
	return accepted, nil
}

func digestOfVariant(tarball []byte, variant func(dir string) error) (string, error) {
	dir, err := os.MkdirTemp("", "compiler-variant-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := extract(tarball, dir); err != nil {
		return "", err
	}
	if err := variant(dir); err != nil {
		return "", err
	}
	return compilerdigest.OfDirectory(dir, nil)
}
