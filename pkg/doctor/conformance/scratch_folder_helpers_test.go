package conformance

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func refuseInsideCases(casesRoot, outDir string) error {
	cases, err := filepath.Abs(casesRoot)
	if err != nil {
		return err
	}
	cases, err = filepath.EvalSymlinks(cases)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(cases, resolveExisting(outDir))
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("proposeReports refuses to write inside the cases folder %s, where expected.json lives", cases)
	}
	return nil
}

// resolveExisting resolves the links in the longest existing prefix of an absolute path, so a scratch folder reached
// through a link into the cases is recognized before anything is created.
func resolveExisting(path string) string {
	for current := path; ; current = filepath.Dir(current) {
		if real, err := filepath.EvalSymlinks(current); err == nil {
			rest, _ := filepath.Rel(current, path)
			return filepath.Join(real, rest)
		}
		if filepath.Dir(current) == current {
			return path
		}
	}
}

// openEmptyScratch creates dir if needed and opens it as a root, refusing one that already holds anything: an earlier
// file could be a planted link, or a stale report that reads as current.
func openEmptyScratch(dir string) (*os.Root, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(root.FS(), ".")
	if err == nil && len(entries) > 0 {
		err = fmt.Errorf("the scratch folder %s must be empty, so nothing already there is written through or read as a new report", dir)
	}
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	return root, nil
}

// writeNewFile creates name in root and writes data to it. O_EXCL makes it fail on anything already there, a link
// included, so a write never follows a link.
func writeNewFile(root *os.Root, name string, data []byte) error {
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return errors.Join(err, file.Close())
}
