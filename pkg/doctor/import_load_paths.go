package doctor

import "slices"

// loadPathsOf returns the first limit paths besides from at which Claude Code loads the real file real, in path order,
// and how many more there are. They are ways one file is reached, one thing to fix, so the rest are only counted,
// from the list's length, so a finding costs time and memory bounded by limit however many links reach the file
// (consensus panel round 14, Q28; review rounds 2 and 3, R2-M3, R3-L5). The list is in UTF-8 byte order of its paths,
// so from is found in it by binary search.
func (w *walker) loadPathsOf(real, from string, limit int) ([]string, int) {
	return otherPaths(w.imports.loadedAt[real], from, limit)
}

// otherPaths returns the first limit paths of all, which is in UTF-8 byte order, besides from, and how many more there
// are.
func otherPaths(all []string, from string, limit int) ([]string, int) {
	others := len(all)
	if _, found := slices.BinarySearch(all, from); found {
		others--
	}
	paths := make([]string, 0, min(limit, others))
	for _, path := range all {
		if len(paths) == limit {
			break
		}
		if path != from {
			paths = append(paths, path)
		}
	}
	return paths, others - len(paths)
}
