package doctor

import (
	"io/fs"
	"slices"
	"strings"
)

// readListing calls the FS and copies each entry's name and type, asking each entry once, so the name it checks is the
// name it keeps whatever a hostile entry answers later (review round 7, R7-M1). A nil entry, or a name that is not one
// path segment, which only a broken FS lists, is dropped and reported as malformed.
func readListing(fsys fs.FS, name string) ([]listedEntry, bool, error) {
	entries, err := fs.ReadDir(fsys, name)
	malformed := false
	copied := make([]listedEntry, 0, len(entries))
	for _, entry := range entries {
		if entry == nil {
			malformed = true
			continue
		}
		name := entry.Name()
		if !isEntryName(name) {
			malformed = true
			continue
		}
		copied = append(copied, listedEntry{name: name, mode: entry.Type()})
	}
	slices.SortFunc(copied, func(a, b listedEntry) int { return strings.Compare(a.name, b.name) })
	return copied, malformed, err
}

func withoutRepeatedNames(entries []listedEntry) ([]listedEntry, bool) {
	kept := make([]listedEntry, 0, len(entries))
	repeated := false
	for i, entry := range entries {
		twice := (i > 0 && entries[i-1].name == entry.name) || (i+1 < len(entries) && entries[i+1].name == entry.name)
		if twice {
			repeated = true
			continue
		}
		kept = append(kept, entry)
	}
	return kept, repeated
}

func isEntryName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.Contains(name, "/")
}
