package doctor

// match reports whether the steps match path from its start to its end. It counts a step of work for each step it takes,
// and reports false once tick does.
func (m matchSteps) match(path string, tick func() bool) bool {
	now, then := newStepSet(len(m.steps)), newStepSet(len(m.steps))
	m.enter(now, m.start)
	for _, char := range path {
		if !m.take(char, now, then, tick) {
			return false
		}
		now, then = then, now
		then.clear()
	}
	return now.has[0]
}

// take adds to then the steps that those in now go on at when the next character is char, and reports whether there are
// any. It reports false once tick does.
func (m matchSteps) take(char rune, now, then *stepSet, tick func() bool) bool {
	for _, at := range now.list {
		if !tick() {
			return false
		}
		if step := m.steps[at]; step.kind == stepMatch && step.part.takes(char) {
			m.enter(then, step.next)
		}
	}
	return len(then.list) > 0
}

// enter adds the step at, and every one a split leads on to.
func (m matchSteps) enter(set *stepSet, at int) {
	from := len(set.list)
	set.add(at)
	for ; from < len(set.list); from++ {
		if step := m.steps[set.list[from]]; step.kind == stepSplit {
			set.add(step.next)
			set.add(step.other)
		}
	}
}

func (p excludePart) takes(char rune) bool {
	switch p.kind {
	case partRune:
		return char == p.char
	case partClass:
		return p.class.holds(char)
	case partNotSlash:
		return char != '/'
	}
	return true
}
