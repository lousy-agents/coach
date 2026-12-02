package tstoolchain

import (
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

func assertOnlyIn(t *testing.T, needle string, allowed ...string) {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	err := filepath.Walk(filepath.Join(root, "internal"), func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if !strings.Contains(string(data), needle) {
			return nil
		}
		for _, name := range allowed {
			if filepath.Base(path) == name && filepath.Base(filepath.Dir(path)) == "tstoolchain" {
				return nil
			}
		}
		t.Errorf("%s holds %q, which only %v of tstoolchain may", path, needle, allowed)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
