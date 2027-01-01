package noshow

import (
	"io/fs"
	"slices"
	"strings"
)

// knownFact returns what the run knows about a real path without asking the FS: that it is a folder the run listed, what
// the listing of the folder above says, or else what an Lstat gave. The listings are read where they are, since one more
// map with every path in the tree took a tenth of a large scan.
func (w *walker) knownFact(real string) (pathFact, bool) {
	if own := w.dirs[real]; own != nil && own.err == nil {
		return pathFact{mode: fs.ModeDir}, true
	}
	if entry, listed := w.dirs[folderOf(real)].entry(baseName(real)); listed {
		return pathFact{mode: entry.mode}, true
	}
	fact, found := w.known[real]
	return fact, found
}

// entry returns the entry of that name in d, which may be nil. entries are in byte order of names.
func (d *realDir) entry(name string) (listedEntry, bool) {
	if d == nil {
		return listedEntry{}, false
	}
	at, found := slices.BinarySearchFunc(d.entries, name, func(entry listedEntry, name string) int {
		return strings.Compare(entry.name, name)
	})
	if !found {
		return listedEntry{}, false
	}
	return d.entries[at], true
}
