//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func containmentFixture(t *testing.T) (repoReal, repo, outside string) {
	t.Helper()
	parent := t.TempDir()
	repo = filepath.Join(parent, "repo")
	outside = filepath.Join(parent, "outside")
	for _, dir := range []string{filepath.Join(repo, "pkg"), filepath.Join(repo, "store"), filepath.Join(outside, "pkg")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{filepath.Join(repo, "pkg", "a.js"), filepath.Join(repo, "store", "b.js"), filepath.Join(outside, "pkg", "a.js")} {
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	repoReal, ok := realRepositoryRoot(repo)
	if !ok {
		t.Fatal("the fixture repository does not resolve")
	}
	return repoReal, repo, outside
}
