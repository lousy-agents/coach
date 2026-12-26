package doctor

import "slices"

// maxFolderSteps bounds the work of finding which folders matter to one list of patterns, a few milliseconds. No list
// that people write comes near it.
const maxFolderSteps = 1 << 19

// inEachFolder returns the patterns as they stand in each folder the repository may lie in, one for each different set of
// answers they give about the paths in asked: e itself first. Where two patterns each name a folder, it also takes the
// repository to lie in both, whether or not a path can hold both names. known is false when there are more than
// maxExcludeReadings, or too much work to tell; the first is there all the same.
func (e claudeExcludes) inEachFolder(asked []string, tick func() bool) (readings []claudeExcludes, known bool) {
	left := maxFolderSteps
	counted := func() bool { left--; return left > 0 && tick() }
	found := []foldersAnswer{{excluded: make([]bool, len(asked))}}
	for i, pattern := range e.patterns {
		choices := pattern.answers(e.above[i], asked, counted)
		if found = combined(found, choices); left <= 0 || len(found) > maxExcludeReadings {
			return []claudeExcludes{e}, false
		}
	}
	for _, each := range found {
		readings = append(readings, claudeExcludes{patterns: e.patterns, above: each.above})
	}
	return readings, true
}

// answers returns the pattern's different answers about the paths in asked, over every folder the repository may lie in,
// that of the folder with the steps in usual first.
func (p excludePattern) answers(usual []int, asked []string, tick func() bool) []foldersAnswer {
	usualMatches := p.matchEach(usual, asked, nil, tick)
	found := []foldersAnswer{p.answer(usual, usualMatches)}
	for _, above := range p.steps.folders(tick) {
		more, holdsUsual := without(above, usual)
		if holdsUsual && len(more) == 0 {
			continue
		}
		matches := p.matchEach(above, asked, nil, tick)
		if holdsUsual {
			matches = p.matchEach(more, asked, usualMatches, tick)
		}
		if answer := p.answer(above, matches); !holdsAnswer(found, answer.excluded) {
			found = append(found, answer)
		}
	}
	return found
}

func (p excludePattern) answer(above []int, matches []bool) foldersAnswer {
	excluded := make([]bool, len(matches))
	for i, matched := range matches {
		excluded[i] = matched != p.negated
	}
	return foldersAnswer{above: [][]int{above}, excluded: excluded}
}

// matchEach reports for each path whether the steps match it from those in from on, or it is one of matched.
func (p excludePattern) matchEach(from []int, paths []string, matched []bool, tick func() bool) []bool {
	matches := make([]bool, len(paths))
	for i, path := range paths {
		matches[i] = matched != nil && matched[i] || p.steps.match(from, path, tick)
	}
	return matches
}

// without returns the steps in all that are not in some, and whether all holds each of some.
func without(all, some []int) (rest []int, holdsSome bool) {
	for _, step := range all {
		if !slices.Contains(some, step) {
			rest = append(rest, step)
		}
	}
	return rest, len(rest)+len(some) == len(all)
}
