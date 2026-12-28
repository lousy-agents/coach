package noshow

import (
	"slices"
	"strconv"
)

// stepClasses puts steps from which every folder leads to the same answers in one class. So after a folder a and a folder
// b, **/a/** and **/b/** are where **/a/** alone is, and a search does not go through each mix of a list of such patterns.
type stepClasses struct {
	steps   matchSteps
	classes []int
	// known holds the class of each description of a step, and is where a new one gets its number.
	known map[string]int
	next  *stepSet
}

// classOf returns the class of step, which goes on to steps that have theirs, since a pattern's steps are made from its end,
// or to itself. One that goes on to any other has a class of its own.
func (c stepClasses) classOf(step, owner int, matched []bool) int {
	goesOn, isKnown := c.goesOn(step)
	if !slices.Contains(matched, true) && (len(goesOn) == 0 || goesOn[len(goesOn)-1] == itself) {
		return deadStep
	}
	part := c.steps.steps[step].part
	if !isKnown || part.kind == partClass {
		goesOn = []int{itself - 1 - step}
	}
	description := []byte{}
	for _, number := range append([]int{owner, int(part.kind), int(part.char)}, goesOn...) {
		description = append(strconv.AppendInt(description, int64(number), 10), ' ')
	}
	for _, isMatch := range matched {
		description = strconv.AppendBool(description, isMatch)
	}
	if _, found := c.known[string(description)]; !found {
		c.known[string(description)] = len(c.known) + 1
	}
	return c.known[string(description)]
}

// itself stands for the class of a step among those that it goes on to.
const itself = -1

// goesOn returns the classes that step goes on to, in order. isKnown is false when one of them is not known yet.
func (c stepClasses) goesOn(step int) (classes []int, isKnown bool) {
	c.next.clear()
	c.steps.enter(c.next, c.steps.steps[step].next)
	isKnown = true
	for _, next := range c.next.list {
		switch {
		case c.steps.steps[next].kind != stepMatch, next < step && c.classes[next] == deadStep:
		case next == step:
			classes = append(classes, itself)
		default:
			classes = append(classes, c.classes[next])
			isKnown = isKnown && next < step
		}
	}
	slices.Sort(classes)
	return slices.Compact(classes), isKnown
}
