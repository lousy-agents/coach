package doctor

import "slices"

// foldersAnswer is what some patterns say of each path asked about, in folders whose path leads each pattern to the steps
// in above.
type foldersAnswer struct {
	above    [][]int
	excluded []bool
}

// combined returns the answers of each of found together with each of choices, one more pattern's, without repeating any.
func combined(found, choices []foldersAnswer) []foldersAnswer {
	all := []foldersAnswer{}
	for i := range len(choices) * len(found) {
		if len(all) > maxExcludeReadings {
			break
		}
		if both := found[i%len(found)].with(choices[i/len(found)]); !holdsAnswer(all, both.excluded) {
			all = append(all, both)
		}
	}
	return all
}

func holdsAnswer(answers []foldersAnswer, excluded []bool) bool {
	return slices.ContainsFunc(answers, func(each foldersAnswer) bool { return slices.Equal(each.excluded, excluded) })
}

// with returns the answer of a's patterns and b's together.
func (a foldersAnswer) with(b foldersAnswer) foldersAnswer {
	both := foldersAnswer{above: slices.Concat(a.above, b.above), excluded: slices.Clone(a.excluded)}
	for i, excluded := range b.excluded {
		both.excluded[i] = both.excluded[i] || excluded
	}
	return both
}
