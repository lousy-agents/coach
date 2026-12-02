// Package compilerdigest is the digest of a package's tree, the way an installed directory and a published tarball are
// compared: file for file, with the bytes and the executable bit of each. Two trees have one digest only when they are the same
// set of regular files, so a file added, changed or replaced by a link changes it.
package compilerdigest

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// MaxFiles and MaxBytes bound what is hashed, so that a directory that is not a real package is refused and not walked on.
const (
	MaxFiles = 20000
	MaxBytes = 512 << 20
)

// ErrNotAPackageTree is a tree that holds a link or another file that is not regular, or more than the bounds allow.
var ErrNotAPackageTree = errors.New("not a tree of regular files within the bounds")

type entry struct {
	path       string
	executable bool
	sum        [sha256.Size]byte
}

// Digest accumulates the files of one tree.
type Digest struct {
	entries []entry
	files   int
	bytes   int64
}

// Add records one regular file. path is slash-separated and relative to the package root.
func (d *Digest) Add(path string, executable bool, content io.Reader) error {
	d.files++
	if d.files > MaxFiles {
		return ErrNotAPackageTree
	}
	hash := sha256.New()
	written, err := io.Copy(hash, io.LimitReader(content, MaxBytes-d.bytes+1))
	if err != nil {
		return err
	}
	d.bytes += written
	if d.bytes > MaxBytes {
		return ErrNotAPackageTree
	}
	var sum [sha256.Size]byte
	copy(sum[:], hash.Sum(nil))
	d.entries = append(d.entries, entry{path: path, executable: executable, sum: sum})
	return nil
}

// Sum is the digest of the files added, independent of the order they were added in.
func (d *Digest) Sum() string {
	sorted := append([]entry(nil), d.entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].path < sorted[j].path })
	tree := sha256.New()
	for _, e := range sorted {
		mode := "-"
		if e.executable {
			mode = "x"
		}
		fmt.Fprintf(tree, "%s\x00%s\x00%s\n", e.path, mode, hex.EncodeToString(e.sum[:]))
	}
	return hex.EncodeToString(tree.Sum(nil))
}

// OfTarball is the digest of an npm tarball's package, whose entries sit under one leading directory.
func OfTarball(compressed io.Reader) (string, error) {
	unzipped, err := gzip.NewReader(compressed)
	if err != nil {
		return "", err
	}
	defer func() { _ = unzipped.Close() }()
	reader := tar.NewReader(unzipped)
	var digest Digest
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return digest.Sum(), nil
		}
		if err != nil {
			return "", err
		}
		if header.Typeflag == tar.TypeDir {
			continue
		}
		if header.Typeflag != tar.TypeReg {
			return "", fmt.Errorf("%s: %w", header.Name, ErrNotAPackageTree)
		}
		_, relative, found := strings.Cut(header.Name, "/")
		if !found {
			return "", fmt.Errorf("%s: %w", header.Name, ErrNotAPackageTree)
		}
		if err := digest.Add(relative, header.Mode&0o111 != 0, reader); err != nil {
			return "", err
		}
	}
}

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
