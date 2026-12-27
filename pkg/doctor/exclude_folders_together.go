package doctor

// answersTogether returns the different answers that the patterns give together, over every folder the repository may lie
// in, the usual one first. ok is false when there are more than maxExcludeReadings, or tick reported false.
func answersTogether(alone []patternAnswers, tick func() bool) (found []foldersAnswer, ok bool) {
	joined := joinPatterns(alone)
	classes, ok := joined.classesOf(alone)
	if !ok {
		return nil, false
	}
	folders, ok := joined.steps.folders(classes, tick)
	if !ok {
		return nil, false
	}
	found = []foldersAnswer{usualAnswer(alone)}
	for _, at := range folders {
		answer, ok := joined.answer(alone, at)
		if !ok {
			return nil, false
		}
		if holdsAnswer(found, answer.excluded) {
			continue
		}
		if found = append(found, answer); len(found) > maxExcludeReadings {
			return nil, false
		}
	}
	return found, true
}

func usualAnswer(alone []patternAnswers) foldersAnswer {
	usual := alone[0].answers[0]
	for _, each := range alone[1:] {
		usual = usual.with(each.answers[0])
	}
	return usual
}

// answer returns what the patterns say in the folder that leads to the steps in at.
func (j joinedPatterns) answer(alone []patternAnswers, at []int) (foldersAnswer, bool) {
	answer := foldersAnswer{excluded: make([]bool, len(alone[0].answers[0].excluded))}
	for i, each := range alone {
		own, ok := each.in(j.stepsOf(i, at))
		if !ok {
			return foldersAnswer{}, false
		}
		answer = answer.with(own)
	}
	return answer, true
}

// in returns what the pattern says in the folder that leads it to the steps in above.
func (p patternAnswers) in(above []int) (foldersAnswer, bool) {
	if !p.namesFolder() {
		return p.answers[0], true
	}
	matched, ok := p.matches.from(above)
	if !ok {
		return foldersAnswer{}, false
	}
	return p.pattern.answer(above, matched), true
}
