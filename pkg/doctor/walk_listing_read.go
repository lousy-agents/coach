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
	if !hasRepeatedName(entries) {
		return entries, false
	}
	kept := make([]listedEntry, 0, len(entries))
	for i, entry := range entries {
		twice := (i > 0 && entries[i-1].name == entry.name) || (i+1 < len(entries) && entries[i+1].name == entry.name)
		if twice {
			continue
		}
		kept = append(kept, entry)
	}
	return kept, true
}

func hasRepeatedName(sorted []listedEntry) bool {
	for i := 1; i < len(sorted); i++ {
		if sorted[i-1].name == sorted[i].name {
			return true
		}
	}
	return false
}

func isEntryName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.Contains(name, "/")
}
