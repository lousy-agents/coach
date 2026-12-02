// Command compiler-digests writes, or checks, the table of tree digests of the published TypeScript compiler packages that
// Coach runs a project's own compiler against. The digests come from the registry's tarballs, whose integrity is checked first
// against the lockfile of js/semantics, and never from an installed node_modules.
//
//	go run ./internal/tstestutil/compilerdigestgen -write internal/codesignalcli/tstoolchain/published_compiler_digests.go
//	go run ./internal/tstestutil/compilerdigestgen -check [-all-platforms]
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/compilerdigest"
)

func main() {
	write := flag.String("write", "", "write the table to this Go file")
	writeStubs := flag.String("write-stubs", "", "write the table of the stub and variant digests, which only the stub build accepts, to this Go file")
	check := flag.Bool("check", false, "recompute the digests and fail when the table differs")
	all := flag.Bool("all-platforms", false, "with -check, every platform's native package and not only this one's")
	flag.Parse()
	if err := run(*write, *writeStubs, *check, *all); err != nil {
		fmt.Fprintln(os.Stderr, "compiler-digests:", err)
		os.Exit(1)
	}
}

func run(write, writeStubs string, check, all bool) error {
	packages, err := publishedPackages()
	if err != nil {
		return err
	}
	if check && !all {
		packages = thisPlatformOnly(packages)
	}
	digests, stubs, err := digestPackages(packages)
	if err != nil {
		return err
	}
	if check {
		return errors.Join(compareToTable(digests), compareToStubTable(stubs))
	}
	if writeStubs != "" {
		if err := writeStubTable(writeStubs, stubs); err != nil {
			return err
		}
	}
	return writeTable(write, digests)
}

// digestPackages is the published digest of each package, and the digests besides it that the build for specs accepts.
func digestPackages(packages map[string]lockPackage) (published map[string]string, stubs map[string][]string, err error) {
	published, stubs = map[string]string{}, map[string][]string{}
	for key, pkg := range packages {
		tarball, err := fetchTarball(pkg)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", key, err)
		}
		if published[key], err = compilerdigest.OfTarball(bytes.NewReader(tarball)); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", key, err)
		}
		if stubs[key], err = stubDigestsOf(key, tarball); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", key, err)
		}
	}
	return published, stubs, nil
}
