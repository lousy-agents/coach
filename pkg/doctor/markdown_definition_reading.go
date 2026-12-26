package doctor

// definitionLinesIn reads the whole text of a paragraph as far as it has come.
func definitionLinesIn(text []byte) definitionLines {
	label := linkLabelLength(text)
	switch {
	case label == 0 && len(text) > 0 && text[0] == '[' && !holdsBracket(text[1:]):
		return definitionLines{state: inLabel}
	case label == 0 || label == len(text) || text[label] != ':':
		return definitionLines{}
	case isBlankText(text[label+1:]):
		return definitionLines{state: beforeTarget}
	}
	spans := codeSpans{text: text, charge: func(int) bool { return true }}
	return afterDefinitionColon(linkTail{text: text, spans: &spans, at: label + 1})
}

// afterDefinitionColon reads what follows a definition's colon, as definitionEnd does.
func afterDefinitionColon(tail linkTail) definitionLines {
	end := definitionEnd(tail)
	if !tail.space() || !tail.target() || !tail.space() {
		return definitionLines{}
	}
	if tail.at == len(tail.text) {
		return definitionLines{state: beforeTitle}
	}
	closing := titleClosing(tail.text[tail.at])
	switch hasTitle := tail.startsTitle() && tail.at > tail.targetEnd; {
	case hasTitle && !tail.quotedTitle() && tail.at == len(tail.text):
		return definitionLines{state: inTitle, closing: closing}
	case hasTitle && end == len(tail.text):
		return definitionLines{state: wholeDefinition}
	}
	return definitionLines{}
}
