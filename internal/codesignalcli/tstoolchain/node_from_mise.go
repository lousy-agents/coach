package tstoolchain

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// nodeComesFromMise reports whether the node on PATH lies under mise's data directory, as an installed tool or a shim.
// Each path is also tried with its symlinks resolved, so a data directory or a PATH entry reached through a link is not
// missed; the unresolved spelling is kept because a real shim resolves to the mise binary, outside the data directory.
var nodeComesFromMise = func() bool {
	node, err := exec.LookPath("node")
	if err != nil {
		return false
	}
	node, err = filepath.Abs(node)
	if err != nil {
		return false
	}
	dataDir := miseDataDir()
	if dataDir == "" {
		return false
	}
	for _, candidate := range pathSpellings(node) {
		for _, root := range pathSpellings(dataDir) {
			if underMiseTools(candidate, root) {
				return true
			}
		}
	}
	return false
}

func underMiseTools(node, dataDir string) bool {
	for _, sub := range []string{"installs", "shims"} {
		if strings.HasPrefix(node, filepath.Join(dataDir, sub)+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// pathSpellings is path as given, with its directory's symlinks resolved, and fully resolved.
func pathSpellings(path string) []string {
	spellings := []string{path}
	if dir, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
		spellings = append(spellings, filepath.Join(dir, filepath.Base(path)))
	}
	if full, err := filepath.EvalSymlinks(path); err == nil {
		spellings = append(spellings, full)
	}
	return spellings
}

// miseDataDir is where mise keeps installed tools, by mise's own lookup order.
func miseDataDir() string {
	if dir := os.Getenv("MISE_DATA_DIR"); dir != "" {
		return dir
	}
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "mise")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "mise")
}
