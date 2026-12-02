package main

import (
	"os"
	"testing"
)

// The table of digests is the published packages' own, so it is recomputed from the registry's tarballs, whose integrity is
// checked first, and any difference fails: a package republished, a lockfile that moved to a version the table does not know, or
// a table edited by hand. -short skips it for a run with no network; CI does not use -short. Every platform's native package is
// checked by `go run ./internal/tstestutil/compilerdigestgen -check -all-platforms`.
func TestTheTableOfDigestsMatchesTheRegistry(t *testing.T) {
	if testing.Short() {
		t.Skip("recomputes digests from the registry's tarballs")
	}
	if err := os.Chdir("../../.."); err != nil {
		t.Fatal(err)
	}

	if err := run("", "", true, false); err != nil {
		t.Errorf("run(check) = %v, want the table to match the registry", err)
	}
}

func TestATarballThatIsNotTheOneTheLockfilePinsIsRefused(t *testing.T) {
	err := verifyIntegrity([]byte("not the published package"), "sha512-"+"AAAA")
	if err == nil {
		t.Error("verifyIntegrity accepted a tarball that has another digest than the lockfile's")
	}
	if verifyIntegrity([]byte("x"), "sha1-abc") == nil {
		t.Error("verifyIntegrity accepted an integrity that is not sha512")
	}
}
