package doctor

// parseSingleQuoted reads 'it”s', where ” stands for one quote.
func parseSingleQuoted(text []byte, start, end int, tick func() bool) (frontmatterString, int, frontmatterProblem) {
	var kept keptBytes
	ticker := newScanTicker(start, tick)
	for i := start + 1; i < end; i++ {
		if !ticker.at(i) {
			return kept.value(start, end), end, frontmatterProblem{}
		}
		if text[i] != '\'' {
			kept.add(text[i])
			continue
		}
		if i+1 < end && text[i+1] == '\'' {
			kept.add('\'')
			i++
			continue
		}
		return kept.value(start, i+1), i + 1, frontmatterProblem{}
	}
	return frontmatterString{}, 0, frontmatterProblem{offset: start, reason: ReasonMultilineValue}
}
