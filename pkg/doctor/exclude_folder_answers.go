package doctor

import "slices"

// foldersAnswer is what some patterns say of each path asked about, in folders whose path leads each pattern to the steps
// in above.
type foldersAnswer struct {
	above    [][]int
	excluded []bool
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
