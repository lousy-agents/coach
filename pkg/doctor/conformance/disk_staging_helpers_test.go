package conformance

import (
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/pkg/doctor/osfs"
)

// stageOSFSTree writes the case under parent, repo/ as the scan root and outside/ beside it, and opens repo/ with
// osfs. Files and folders are written first and links last, and no link sits above a file, so no write goes through
// a link.
func stageOSFSTree(c loadedCase, parent string) (*osfs.FS, error) {
	repoDir := filepath.Join(parent, repoFolder)
	if err := writeCaseTree(repoDir, c.repo); err != nil {
		return nil, err
	}
	if c.spec.OutsideRoot {
		if err := writeCaseTree(filepath.Join(parent, outsideDir), c.outside); err != nil {
			return nil, err
		}
	}
	if err := writeLinks(repoDir, c.spec.Links); err != nil {
		return nil, err
	}
	return osfs.Open(repoDir)
}

func writeCaseTree(root string, tree caseTree) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	for rel := range tree.folders {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(rel)), 0o755); err != nil {
			return err
		}
	}
	for rel, data := range tree.files {
		if err := writeStagedFile(filepath.Join(root, filepath.FromSlash(rel)), data); err != nil {
			return err
		}
	}
	return nil
}

func writeStagedFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
