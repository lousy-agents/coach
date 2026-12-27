package doctor

// stepMatcher matches many paths with the same steps, in the same memory.
type stepMatcher struct {
	matchSteps
	now, then *stepSet
}

func newStepMatcher(steps matchSteps) stepMatcher {
	return stepMatcher{matchSteps: steps, now: newStepSet(len(steps.steps)), then: newStepSet(len(steps.steps))}
}

// match reports whether the steps match a / and then path, to its end, from any of the steps in from on. It counts a step
// of work for each step it takes, and reports false once tick does.
func (m stepMatcher) match(from []int, path string, tick func() bool) bool {
	now, then := m.now, m.then
	now.clear()
	then.clear()
	for _, step := range from {
		now.add(step)
	}
	if !m.take('/', now, then, tick) {
		return false
	}
	for _, char := range path {
		now, then = then, now
		then.clear()
		if !m.take(char, now, then, tick) {
			return false
		}
	}
	return then.has[0]
}

// after returns the steps that text leads to from the start.
func (m matchSteps) after(text string, tick func() bool) []int {
	now, then := newStepSet(len(m.steps)), newStepSet(len(m.steps))
	m.enter(now, m.start)
	for _, char := range text {
		m.take(char, now, then, tick)
		now, then = then, now
		then.clear()
	}
	return now.list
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
