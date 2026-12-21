package doctor

// nextToken compiles the element at text[i] and returns where the next one starts.
func (c *patternCompiler) nextToken(i int) (wildToken, int) {
	text := c.text
	switch text[i] {
	case '*':
		end := c.runEnd(i, '*')
		return wildToken{kind: wildStars, stars: int8(min(end-i, 2))}, end
	case '?':
		end := c.runEnd(i, '?')
		return wildToken{kind: wildAny, n: int32(end - i)}, end
	case '[':
		return c.bracket(i)
	case '\\':
		if i+1 == len(text) {
			return wildToken{kind: wildNever}, i + 1
		}
		return wildToken{kind: wildLiteral, escaped: true, off: int32(i + 1), n: 1}, i + 2
	}
	if starNextTo(text, i) {
		return wildToken{kind: wildLiteral, off: int32(i), n: 1}, i + 1
	}
	end := i + 1
	for end < len(text) && !isWildSpecial(text[end]) && !starNextTo(text, end) {
		end++
	}
	return wildToken{kind: wildLiteral, off: int32(i), n: int32(end - i)}, end
}

func (c *patternCompiler) bracket(i int) (wildToken, int) {
	set, end, ok := compileBracket(c.text, i+1, c.read, c.chargeTo)
	if !ok {
		return wildToken{kind: wildBroken}, end
	}
	index, found := c.sets[set]
	if !found {
		index = int32(len(c.rules.sets))
		c.rules.sets = append(c.rules.sets, set)
		c.sets[set] = index
	}
	return wildToken{kind: wildSet, off: index}, end
}

func (c *patternCompiler) runEnd(i int, b byte) int {
	for i < len(c.text) && c.text[i] == b {
		i++
	}
	return i
}

// starNextTo reports a "/" at text[i] with a star right before or after it, which stays a token of its own so the run
// of stars can see it.
func starNextTo(text string, i int) bool {
	return text[i] == '/' && (i > 0 && text[i-1] == '*' || i+1 < len(text) && text[i+1] == '*')
}

// isWildSpecial reports a byte that starts an element other than a run of plain bytes.
func isWildSpecial(b byte) bool {
	return b == '*' || b == '?' || b == '[' || b == '\\'
}
