package doctor

import "slices"

// answers returns the pattern's different answers about the paths that matches asks about, over every folder the repository
// may lie in, that of the folder with the steps in usual first. ok is false when there are more than maxExcludeReadings, or
// the look had to stop.
func (p excludePattern) answers(usual []int, matches folderMatches) (found []foldersAnswer, ok bool) {
	folders, ok := p.steps.folders(nil, matches.tick)
	if !ok {
		return nil, false
	}
	for _, above := range slices.Insert(folders, 0, usual) {
		matched, ok := matches.from(above)
		if !ok {
			return nil, false
		}
		if answer := p.answer(above, matched); !holdsAnswer(found, answer.excluded) {
			found = append(found, answer)
		}
		if len(found) > maxExcludeReadings {
			return nil, false
		}
	}
	return found, true
}

func (p excludePattern) answer(above []int, matches []bool) foldersAnswer {
	excluded := make([]bool, len(matches))
	for i, matched := range matches {
		excluded[i] = matched != p.negated
	}
	return foldersAnswer{above: [][]int{above}, excluded: excluded}
}
