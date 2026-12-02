package tstoolchain

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The path of a compiler that Coach runs reaches the analyzer from one place: a candidate that ClassifyCandidate compared with
// the digests it accepts. These pin the places where that can come from, so that a second route to the analyzer cannot be added
// without this changing.
func TestAnEligibleCandidateIsMadeOnlyWhereTheCompilerIsCompared(t *testing.T) {
	assertOnlyIn(t, "Class = ClassEligible", "compiler_candidate.go")
}

func TestAWinningCompilerIsChosenOnlyFromAnEligibleCandidate(t *testing.T) {
	assertOnlyIn(t, "a.Winner = ", "compiler_aggregate.go")
	assertOnlyIn(t, "CompilerResolution{", "compiler_resolution.go")
}

func assertOnlyIn(t *testing.T, needle, allowed string) {
	t.Helper()
	for _, path := range productionSources(t) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), needle) && !isInTstoolchain(path, allowed) {
			t.Errorf("%s holds %q, which only %s of tstoolchain may", path, needle, allowed)
		}
	}
}

func isInTstoolchain(path, name string) bool {
	return filepath.Base(path) == name && filepath.Base(filepath.Dir(path)) == "tstoolchain"
}

func productionSources(t *testing.T) []string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(filepath.Join("..", "..", "..", "internal"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			paths = append(paths, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}
