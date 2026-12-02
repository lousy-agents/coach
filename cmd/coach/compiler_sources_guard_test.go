//go:build !coachstubcompilers

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// The command a user runs accepts the packages npm publishes for the compiler and nothing else: for every package of the
// published table, exactly its digest, and for none of them a stub or a variant.
func TestTheProductionWiringAcceptsExactlyThePublishedTable(t *testing.T) {
	table, err := os.ReadFile(filepath.Join("..", "..", "internal", "codesignalcli", "tstoolchain", "published_compiler_digests.go"))
	if err != nil {
		t.Fatal(err)
	}
	entries := regexp.MustCompile(`"((?:@typescript/)?[a-z0-9-]+)@([0-9.]+)":\s*"([0-9a-f]{64})"`).FindAllStringSubmatch(string(table), -1)
	if len(entries) < 20 {
		t.Fatalf("read %d packages from the published table, want the compiler and every platform's package", len(entries))
	}
	accepts := productionCompilerSources().Digests

	for _, entry := range entries {
		name, version, published := entry[1], entry[2], entry[3]
		got := accepts(name, version)
		if len(got) != 1 || got[0] != published {
			t.Errorf("%s@%s accepts %v, want only the published %s", name, version, got, published)
		}
		for _, stub := range tstestutil.StubDigests(name, version) {
			if stub == published {
				continue
			}
			for _, accepted := range got {
				if accepted == stub {
					t.Errorf("%s@%s accepts the stub %s", name, version, stub)
				}
			}
		}
	}
	if got := accepts("typescript", "7.0.99"); len(got) != 0 {
		t.Errorf("a version that is not published accepts %v", got)
	}
	if buildMarker != "" {
		t.Errorf("buildMarker = %q, want none in the build users run", buildMarker)
	}
}
