package doctor

// afterDefinitionTarget is readDefinition from the end of the address, at, on.
func afterDefinitionTarget(text []byte, at int) (end int, soFar definitionLines) {
	afterTarget := afterSpaces(text, at)
	withoutTitle := nextLineAt(text, afterTarget)
	if withoutTitle == len(text) {
		soFar.state = beforeTitle
	}
	start := afterTarget
	if withoutTitle >= 0 && afterTarget < len(text) {
		start = afterIndent(text, withoutTitle)
	}
	if start == at || start == len(text) || titleClosing(text[start]) == 0 {
		return withoutTitle, soFar
	}
	length, closed := titleLength(text[start+1:], titleClosing(text[start]))
	afterTitle := start + 1 + length
	switch {
	case closed:
		if next := nextLineAt(text, afterSpaces(text, afterTitle)); next >= 0 {
			if next == len(text) {
				soFar.state = wholeDefinition
			}
			return next, soFar
		}
	case afterTitle == len(text):
		return withoutTitle, definitionLines{state: inTitle, closing: titleClosing(text[start])}
	}
	return withoutTitle, soFar
}
