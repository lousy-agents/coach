package compilerdigest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// OfDirectory is the digest of the tree at dir, walked without following a link: a symlink or a file that is not regular is
// an error. A package manager's own shims for the package's binaries, named in shims, may sit at node_modules/.bin/<name> of
// the package, and are left out.
func OfDirectory(dir string, shims []string) (string, error) {
	var digest Digest
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: %w", relative, ErrNotAPackageTree)
		}
		if isShim(relative, shims) {
			return nil
		}
		return addFile(&digest, path, relative, info)
	})
	if err != nil {
		return "", err
	}
	return digest.Sum(), nil
}

func isShim(relative string, shims []string) bool {
	for _, name := range shims {
		if relative == "node_modules/.bin/"+name {
			return true
		}
	}
	return false
}

func addFile(digest *Digest, path, relative string, info fs.FileInfo) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	return digest.Add(relative, info.Mode()&0o111 != 0, file)
}
