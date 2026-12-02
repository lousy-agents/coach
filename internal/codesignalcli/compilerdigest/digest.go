// Package compilerdigest is the digest of a package's tree, the way an installed directory and a published tarball are
// compared: file for file, with the bytes and the executable bit of each. Two trees have one digest only when they are the same
// set of regular files, so a file added, changed or replaced by a link changes it.
package compilerdigest

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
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
