package doctor

// maxFolderSteps bounds the work of finding which folders matter to one list of patterns, about a tenth of a second. A
// repository with several hundred memory files and a handful of ordinary patterns stays well below it.
const maxFolderSteps = 1 << 21

// inEachFolder returns the patterns as they stand in each folder the repository may lie in, one for each different set of
// answers they give about the paths in asked: e itself first. known is false when there are more than maxExcludeReadings,
// or too much work to tell; the first is there all the same.
func (e claudeExcludes) inEachFolder(asked []string, tick func() bool) (readings []claudeExcludes, known bool) {
	left := maxFolderSteps
	counted := func() bool { left--; return left > 0 && tick() }
	alone, ok := e.answersAlone(asked, counted)
	if !ok {
		return []claudeExcludes{e}, false
	}
	found, ok := answersTogether(alone, counted)
	if !ok {
		return []claudeExcludes{e}, false
	}
	for _, each := range found {
		readings = append(readings, claudeExcludes{patterns: e.patterns, above: each.above})
	}
	return readings, true
}

// patternAnswers are the different answers of one pattern about the paths asked about, that of the folder the run takes the
// repository to lie in first.
type patternAnswers struct {
	pattern excludePattern
	matches folderMatches
	answers []foldersAnswer
}

// answersAlone returns what each pattern says when the others play no part.
func (e claudeExcludes) answersAlone(asked []string, tick func() bool) ([]patternAnswers, bool) {
	alone := make([]patternAnswers, len(e.patterns))
	for i, pattern := range e.patterns {
		matches := newFolderMatches(pattern, asked, tick)
		answers, ok := pattern.answers(e.above[i], matches)
		if !ok {
			return nil, false
		}
		alone[i] = patternAnswers{pattern: pattern, matches: matches, answers: answers}
	}
	return alone, true
}

// namesFolder reports whether the pattern says something else in some folder.
func (p patternAnswers) namesFolder() bool { return len(p.answers) > 1 }
