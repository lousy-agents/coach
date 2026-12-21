package doctor

// loadPathsOf returns the first limit paths besides from at which Claude Code loads the real file real, in path order,
// and how many more there are. They are ways one file is reached, one thing to fix, so the rest are only counted,
// and a finding's memory stays bounded by limit however many links reach the file (consensus panel round 14, Q28;
// review round 2, R2-M3).
func (w *walker) loadPathsOf(real, from string, limit int) ([]string, int) {
	paths := []string{}
	leftOut := 0
	for _, path := range w.imports.loadedAt[real] {
		switch {
		case path == from:
		case len(paths) < limit:
			paths = append(paths, path)
		default:
			leftOut++
		}
	}
	return paths, leftOut
}
