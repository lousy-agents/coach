package doctor

// countMarks returns how many [ text holds and how many runs of * or _, so the lists of them are made in one piece: a
// long one that grew would be copied again and again, for longer than a run may go without a look at its context.
func countMarks(text []byte) (brackets, runs int) {
	for at, c := range text {
		switch c {
		case '[':
			brackets++
		case '*', '_':
			if at == 0 || text[at-1] != c {
				runs++
			}
		}
	}
	return brackets, runs
}
