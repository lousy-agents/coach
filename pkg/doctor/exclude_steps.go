package doctor

// matchStep is one step of matching a path: match a character and go on at next, or, for a stepSplit, go on at both next
// and other without one. stepDone is the end.
type matchStep struct {
	kind        stepKind
	part        excludePart
	next, other int
}

type stepKind int8

const (
	stepMatch stepKind = iota
	stepSplit
	stepDone
)

// matchSteps is an exclude pattern as steps, matched by following every way through them at once, so the time a match
// takes grows with the path's length times the pattern's, and never faster.
type matchSteps struct {
	steps []matchStep
	start int
}

func newMatchSteps(whole excludePart) matchSteps {
	m := matchSteps{steps: []matchStep{{kind: stepDone}}}
	m.start = m.add(whole, 0)
	return m
}

func (m *matchSteps) step(s matchStep) int {
	m.steps = append(m.steps, s)
	return len(m.steps) - 1
}

// join adds the steps of other, which are then gone through at once with those that are there.
func (m *matchSteps) join(other matchSteps) {
	first := len(m.steps)
	for _, step := range other.steps {
		step.next += first
		step.other += first
		m.steps = append(m.steps, step)
	}
	m.start = m.step(matchStep{kind: stepSplit, next: m.start, other: first + other.start})
}

// add adds the steps of part, which go on at next, and returns the first.
func (m *matchSteps) add(part excludePart, next int) int {
	switch part.kind {
	case partAll:
		for i := len(part.parts) - 1; i >= 0; i-- {
			next = m.add(part.parts[i], next)
		}
		return next
	case partOneOf:
		first := m.add(part.parts[0], next)
		for _, choice := range part.parts[1:] {
			first = m.step(matchStep{kind: stepSplit, next: first, other: m.add(choice, next)})
		}
		return first
	case partMaybe:
		return m.step(matchStep{kind: stepSplit, next: m.add(part.parts[0], next), other: next})
	case partMany, partSome:
		loop := m.step(matchStep{kind: stepSplit, other: next})
		body := m.add(part.parts[0], loop)
		m.steps[loop].next = body
		if part.kind == partSome {
			return body
		}
		return loop
	}
	return m.step(matchStep{part: part, next: next})
}
