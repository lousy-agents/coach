package doctor_test

import (
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing/fstest"

	. "github.com/onsi/gomega"
)

// brokenListingFS fails the listing of the folders in unreadable, and adds a name that is not one path segment to the
// listing of the folders in malformed, which the walk drops.
type brokenListingFS struct {
	fstest.MapFS
	unreadable, malformed map[string]bool
}

func (b brokenListingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if b.unreadable[name] {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrPermission}
	}
	entries, err := b.MapFS.ReadDir(name)
	if b.malformed[name] {
		entries = append(entries, namedEntry("bad/name"))
	}
	return entries, err
}

// withBrokenListings picks, from seed, about one real folder in eight to fail its listing and one in eight to list a
// malformed name.
func withBrokenListings(tree fstest.MapFS, seed uint64) brokenListingFS {
	random := rand.New(rand.NewPCG(seed, seed+1))
	broken := brokenListingFS{MapFS: tree, unreadable: map[string]bool{}, malformed: map[string]bool{}}
	for _, dir := range slices.Sorted(maps.Keys(newReferenceTree(tree).dirs)) {
		switch random.IntN(8) {
		case 0:
			broken.unreadable[dir] = true
		case 1:
			broken.malformed[dir] = true
		}
	}
	return broken
}

// shuffledListingFS lists every folder's entries in an order picked from seed.
type shuffledListingFS struct {
	fstest.MapFS
	seed uint64
}

func (s shuffledListingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := s.MapFS.ReadDir(name)
	random := rand.New(rand.NewPCG(s.seed, uint64(len(name))))
	random.Shuffle(len(entries), func(i, j int) { entries[i], entries[j] = entries[j], entries[i] })
	return entries, err
}

// writeMapTree writes tree's folders, files and links below dir on disk.
func writeMapTree(dir string, tree fstest.MapFS) {
	for _, name := range slices.Sorted(maps.Keys(tree)) {
		file, at := tree[name], filepath.Join(dir, filepath.FromSlash(name))
		Expect(os.MkdirAll(filepath.Join(dir, filepath.FromSlash(path.Dir(name))), 0o755)).To(Succeed())
		switch {
		case file.Mode&fs.ModeSymlink != 0:
			Expect(os.Symlink(string(file.Data), at)).To(Succeed())
		case file.Mode.IsDir():
			Expect(os.MkdirAll(at, 0o755)).To(Succeed())
		default:
			Expect(os.WriteFile(at, file.Data, 0o644)).To(Succeed())
		}
	}
}
