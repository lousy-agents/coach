package doctor

import "slices"

// nameCharacters returns one character of a name for each different way the steps in at can go on: those they name, and the
// first in and the first after each range. The NUL stands for those that none names, since no name in a pattern holds one.
func (m matchSteps) nameCharacters(at []int) []rune {
	characters := []rune{0}
	for _, step := range at {
		switch part := m.steps[step].part; {
		case m.steps[step].kind != stepMatch:
		case part.kind == partRune:
			characters = append(characters, part.char)
		case part.kind == partClass:
			for _, each := range part.class.ranges {
				characters = append(characters, each[0], each[1]+1)
			}
		}
	}
	slices.Sort(characters)
	return slices.DeleteFunc(slices.Compact(characters), func(char rune) bool { return char == '/' })
}
