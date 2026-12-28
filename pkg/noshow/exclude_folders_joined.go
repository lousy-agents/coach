package noshow

// joinedPatterns goes through several patterns as one, so that each set of steps it is at is one that the path of a folder
// leads all of them to.
type joinedPatterns struct {
	steps matchSteps
	// first is where the steps of each pattern start, and after the last where they end.
	first []int
}

// joinPatterns joins the patterns that name a folder. The others say the same everywhere, and take no steps.
func joinPatterns(alone []patternAnswers) joinedPatterns {
	joined := joinedPatterns{steps: matchSteps{steps: []matchStep{{kind: stepDone}}}}
	for _, each := range alone {
		joined.first = append(joined.first, len(joined.steps.steps))
		if each.namesFolder() {
			joined.steps.join(each.pattern.steps)
		}
	}
	joined.first = append(joined.first, len(joined.steps.steps))
	return joined
}

// stepsOf returns the steps in at that are the pattern i's, as they are in it alone.
func (j joinedPatterns) stepsOf(i int, at []int) []int {
	own := []int{}
	for _, step := range at {
		if step >= j.first[i] && step < j.first[i+1] {
			own = append(own, step-j.first[i])
		}
	}
	return own
}
