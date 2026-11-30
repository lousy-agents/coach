package evalharness

import (
	"fmt"
	"os"
	"path/filepath"
)

// checkout makes the working tree the one a commit holds.
func (r detectionRepo) checkout(sha string) error {
	if output, err := runIn(r.dir, nil, "", "git", "checkout", "-q", "--detach", sha); err != nil {
		return fmt.Errorf("git checkout %s: %v: %s", sha, err, output)
	}
	return nil
}

// clear removes everything the last tree left, except git's own files and the compiler.
func (r detectionRepo) clear() error {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == ".git" || entry.Name() == "node_modules" {
			continue
		}
		if err := os.RemoveAll(filepath.Join(r.dir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}
