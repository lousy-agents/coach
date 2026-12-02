//go:build !coachstubcompilers

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/compilerstubs"
)

type publishedPackage struct{ name, version, digest string }

func publishedPackages(t *testing.T) []publishedPackage {
	t.Helper()
	table, err := os.ReadFile(filepath.Join("..", "..", "internal", "codesignalcli", "tstoolchain", "published_compiler_digests.go"))
	if err != nil {
		t.Fatal(err)
	}
	var packages []publishedPackage
	for _, entry := range regexp.MustCompile(`"((?:@typescript/)?[a-z0-9-]+)@([0-9.]+)":\s*"([0-9a-f]{64})"`).FindAllStringSubmatch(string(table), -1) {
		packages = append(packages, publishedPackage{name: entry[1], version: entry[2], digest: entry[3]})
	}
	return packages
}

// The command a user runs accepts the packages npm publishes for the compiler and nothing else: for every package of the
// published table, exactly its digest, and for none of them a stub or a variant.
func TestTheProductionWiringAcceptsExactlyThePublishedTable(t *testing.T) {
	packages := publishedPackages(t)
	if len(packages) < 20 {
		t.Fatalf("read %d packages from the published table, want the compiler and every platform's package", len(packages))
	}
	accepts := productionCompilerSources().Digests

	for _, pkg := range packages {
		if got := accepts(pkg.name, pkg.version); !slices.Equal(got, []string{pkg.digest}) {
			t.Errorf("%s@%s accepts %v, want only the published %s", pkg.name, pkg.version, got, pkg.digest)
		}
	}
	if got := accepts("typescript", "7.0.99"); len(got) != 0 {
		t.Errorf("a version that is not published accepts %v", got)
	}
}

func TestTheProductionWiringAcceptsNoStub(t *testing.T) {
	accepts := productionCompilerSources().Digests

	for _, pkg := range publishedPackages(t) {
		if stub, accepted := anyAccepted(accepts(pkg.name, pkg.version), compilerstubs.Digests(pkg.name, pkg.version)); accepted {
			t.Errorf("%s@%s accepts the stub %s", pkg.name, pkg.version, stub)
		}
	}
	if buildMarker != "" {
		t.Errorf("buildMarker = %q, want none in the build users run", buildMarker)
	}
}

func anyAccepted(accepted, stubs []string) (string, bool) {
	for _, stub := range stubs {
		if slices.Contains(accepted, stub) {
			return stub, true
		}
	}
	return "", false
}
