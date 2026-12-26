package doctor

// maxFolderSteps bounds the work of finding which folders matter to one list of patterns, about a tenth of a second. A
// repository with several hundred memory files and a handful of ordinary patterns stays well below it.
const maxFolderSteps = 1 << 21

// inEachFolder returns the patterns as they stand in each folder the repository may lie in, one for each different set of
// answers they give about the paths in asked: e itself first. Where two patterns each name a folder, it also takes the
// repository to lie in both, whether or not a path can hold both names. known is false when there are more than
// maxExcludeReadings, or too much work to tell; the first is there all the same.
func (e claudeExcludes) inEachFolder(asked []string, tick func() bool) (readings []claudeExcludes, known bool) {
	left := maxFolderSteps
	counted := func() bool { left--; return left > 0 && tick() }
	found := []foldersAnswer{{excluded: make([]bool, len(asked))}}
	for i, pattern := range e.patterns {
		choices, ok := pattern.answers(e.above[i], asked, counted)
		if !ok {
			return []claudeExcludes{e}, false
		}
		if found = combined(found, choices); len(found) > maxExcludeReadings {
			return []claudeExcludes{e}, false
		}
	}
	for _, each := range found {
		readings = append(readings, claudeExcludes{patterns: e.patterns, above: each.above})
	}
	return readings, true
}
