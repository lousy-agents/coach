package noshow

import "strings"

// noInner marks a pattern with no literal between its first token and its last.
const noInner = 1<<16 - 1

// noteRequirements notes in p what every path that tokens match must have: a number of bytes, the literal it ends in and the
// longest literal inside. Most paths lack one of these, and looking for them costs far less than a match, above all for a
// pattern such as **/x/**/*.tmp, whose match tries each folder of the path (#1510). They also cost one step for a pattern
// far longer than any path, whatever its length (review round 4, R4-H1).
func (c *patternCompiler) noteRequirements(p *ignorePattern, tokens []wildToken) {
	p.inner = noInner
	longest := int32(0)
	for i, t := range tokens {
		if c.isOptionalSlash(tokens, i) {
			continue
		}
		p.minBytes += t.leastBytes()
		if t.kind != wildLiteral || i == 0 {
			continue
		}
		if i == len(tokens)-1 {
			p.literalEnd = true
		} else if t.n > longest && i < noInner {
			longest, p.inner = t.n, uint16(i)
		}
	}
}

// isOptionalSlash reports the "/" after a run of stars that is alone, since "**/" matches zero folders.
func (c *patternCompiler) isOptionalSlash(tokens []wildToken, i int) bool {
	return i > 0 && tokens[i-1].kind == wildStars && tokens[i-1].alone && c.slash(tokens[i])
}

// leastBytes is the fewest bytes of a path the token matches.
func (t wildToken) leastBytes() int32 {
	switch t.kind {
	case wildLiteral, wildAny:
		return t.n
	case wildSet:
		return 1
	}
	return 0
}

// mayMatch reports whether text has what every path that p matches has. pattern is p's text with no "/" at its start.
func (rules *ignoreRules) mayMatch(p *ignorePattern, pattern, text string, matching *ignoreMatching) bool {
	switch {
	case len(text) < int(p.minBytes):
		return false
	case p.literalEnd && (text[len(text)-1] != pattern[len(pattern)-1] || !strings.HasSuffix(text, rules.literalAt(p, p.count-1, pattern))):
		return false
	case p.inner == noInner:
		return true
	}
	return matching.search(len(text)) && strings.Contains(text, rules.literalAt(p, int32(p.inner), pattern))
}

func (rules *ignoreRules) literalAt(p *ignorePattern, i int32, pattern string) string {
	token := &rules.tokens[p.first+i]
	return pattern[token.off : token.off+token.n]
}
