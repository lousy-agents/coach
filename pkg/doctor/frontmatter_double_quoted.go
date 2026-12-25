package doctor

// parseDoubleQuoted reads "a\tb", with YAML's escapes.
func parseDoubleQuoted(text []byte, start, end int, tick func() bool) (frontmatterString, int, frontmatterProblem) {
	var kept keptBytes
	ticker := newScanTicker(start, tick)
	for i := start + 1; i < end; i++ {
		if !ticker.at(i) {
			return kept.value(start, end), end, frontmatterProblem{}
		}
		switch text[i] {
		case '"':
			return kept.value(start, i+1), i + 1, frontmatterProblem{}
		case '\\':
			if i+1 == end {
				return frontmatterString{}, 0, frontmatterProblem{offset: start, reason: ReasonMultilineValue}
			}
			length, ok := decodeEscape(text[i+1:end], &kept)
			if !ok {
				return frontmatterString{}, 0, frontmatterProblem{offset: i, reason: ReasonInvalidScalar}
			}
			i += length
		default:
			kept.add(text[i])
		}
	}
	return frontmatterString{}, 0, frontmatterProblem{offset: start, reason: ReasonMultilineValue}
}
