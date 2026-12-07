package tstoolchain

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// nodeComesFromMise reports whether the node on PATH lies under mise's data directory, as an installed tool or a shim.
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
	for _, sub := range []string{"installs", "shims"} {
		if strings.HasPrefix(node, filepath.Join(dataDir, sub)+string(filepath.Separator)) {
			return true
		}
	}
	return false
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
