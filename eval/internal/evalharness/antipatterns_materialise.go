package evalharness

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// materialise copies a variant into dir, reading a source stored with a .txt suffix (main.go.txt, go.mod.txt, a.ts.txt,
// tsconfig.json.txt, .lousy-agents/coach.json.txt) as the file itself, so that a deliberately bad variant is not Go code in the repository that holds it.
func materialise(from, to string) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		target := filepath.Join(to, strippedSuffix(rel))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
}

func strippedSuffix(rel string) string {
	base, found := strings.CutSuffix(rel, ".txt")
	if found && storedWithSuffix(base) {
		return base
	}
	return rel
}

// storedWithSuffix is a file that a variant stores with a .txt suffix: Go and TypeScript sources and the manifests that make a
// directory a Go module or a TypeScript project.
func storedWithSuffix(name string) bool {
	for _, suffix := range []string{".go", ".ts", ".tsx"} {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return slices.Contains([]string{"go.mod", "go.sum", "package.json", "tsconfig.json", policyPath}, name)
}

func commitAll(dir string) error {
	for _, step := range [][]string{
		{"init", "-q"}, {"add", "-A"},
		{"-c", "user.name=coach-eval", "-c", "user.email=coach-eval@example.invalid", "commit", "-q", "-m", "fixture"},
	} {
		if output, err := runIn(dir, nil, "", "git", step...); err != nil {
			return fmt.Errorf("git %s: %v: %s", step[0], err, output)
		}
	}
	return nil
}
