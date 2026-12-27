package doctor

import "slices"

// nameCharacters returns one character of a name for each different way the steps in at can go on: the first in and the
// first after each character or range that they name. The NUL stands for those before them all, since no name in a pattern
// holds one. A / is in no name, so the next character stands for what starts at it.
func (m matchSteps) nameCharacters(at []int) []rune {
	characters := []rune{0}
	for _, step := range at {
		switch part := m.steps[step].part; {
		case m.steps[step].kind != stepMatch:
		case part.kind == partRune:
			characters = append(characters, part.char, part.char+1)
		case part.kind == partClass:
			for _, each := range part.class.ranges {
				characters = append(characters, each[0], each[1]+1)
			}
		}
	}
	for i, char := range characters {
		if char == '/' {
			characters[i] = '/' + 1
		}
	}
	slices.Sort(characters)
	return slices.Compact(characters)
}
