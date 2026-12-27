package doctor

// opensFor applies the rule of three as Claude Code does: a run that can both open and close closes only one that makes no
// multiple of three with it, unless both are multiples. CommonMark applies it to an opener that can close too.
func (m emphasisMark) opensFor(closer emphasisMark) bool {
	if !m.opens || m.char != closer.char {
		return false
	}
	return !closer.opens || closer.size%3 == 0 || (m.size+closer.size)%3 != 0
}

// pair uses one or two marks of each run, drops the marks between them, and returns the mark to go on from.
func (e *emphasis) pair(opener, closer int) int {
	from, to := &e.marks[opener], &e.marks[closer]
	used := 1
	if from.length >= 2 && to.length >= 2 {
		used = 2
	}
	from.length, to.length = from.length-used, to.length-used
	(*e.cuts)[from.cut+1].start -= used
	(*e.cuts)[to.cut].end += used
	from.next, to.previous = closer, opener
	if from.length == 0 {
		e.drop(from)
	}
	if to.length > 0 {
		return closer
	}
	e.drop(to)
	return to.next
}

// drop takes a mark out of the list.
func (e *emphasis) drop(mark *emphasisMark) {
	if mark.previous >= 0 {
		e.marks[mark.previous].next = mark.next
	}
	if mark.next < len(e.marks) {
		e.marks[mark.next].previous = mark.previous
	}
}
