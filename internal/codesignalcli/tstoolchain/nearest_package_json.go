package tstoolchain

import (
	"os"
	"path/filepath"
	"strings"
)

func SelectedRootAbs(worktreeRoot, root string) string {
	if root == "" || root == "." {
		return worktreeRoot
	}
	return filepath.Join(worktreeRoot, filepath.FromSlash(root))
}

func NearestPackageJSONDir(start, ceiling string) (string, bool) {
	start = filepath.Clean(start)
	ceiling = filepath.Clean(ceiling)
	rel, err := filepath.Rel(ceiling, start)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", false
	}

	current := start
	for {
		info, statErr := os.Stat(filepath.Join(current, "package.json"))
		if statErr == nil && !info.IsDir() {
			return current, true
		}
		if current == ceiling {
			return "", false
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", false
		}
		current = parent
	}
}
