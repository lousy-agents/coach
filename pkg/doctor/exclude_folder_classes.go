package doctor

import "slices"

// deadStep is the class of a step from which a pattern matches no path asked about, whatever folder comes first.
const deadStep = 0

// stepNumbers holds the class of each step, or nothing where each step is its own.
type stepNumbers []int

// of returns the numbers of the steps in at, each once, without the dead ones.
func (n stepNumbers) of(at []int) []int {
	if n == nil {
		return at
	}
	classes := make([]int, 0, len(at))
	for _, step := range at {
		if class := n[step]; class != deadStep {
			classes = append(classes, class)
		}
	}
	slices.Sort(classes)
	return slices.Compact(classes)
}

// classesOf returns the class of each step of the joined patterns, or false where the look had to stop.
func (j joinedPatterns) classesOf(alone []patternAnswers) (stepNumbers, bool) {
	c := stepClasses{steps: j.steps, classes: make([]int, len(j.steps.steps)), known: map[string]int{}, next: newStepSet(len(j.steps.steps))}
	for i, each := range alone {
		// What a pattern that is turned round leaves out is not one more set beside those of the others.
		owner := 0
		if each.pattern.negated {
			owner = i + 1
		}
		if !c.add(each, j.first[i], j.first[i+1], owner) {
			return nil, false
		}
	}
	return c.classes, true
}

// add gives each step of pattern, those from first to end, its class.
func (c stepClasses) add(pattern patternAnswers, first, end, owner int) bool {
	for step := first; step < end; step++ {
		if c.steps.steps[step].kind != stepMatch {
			continue
		}
		matched, ok := pattern.matches.from([]int{step - first})
		if !ok {
			return false
		}
		c.classes[step] = c.classOf(step, owner, matched)
	}
	return true
}
