package doctor

// one matches a token that is not a run of stars against the text at t, and returns where the text goes on. A
// literal compares byte by byte, so a text that ends inside it aborts and one that differs does not match, as git's
// dowild does one byte at a time.
func (r *wildRun) one(token wildToken, t int) (int, int) {
	if token.kind == wildLiteral {
		return r.literal(r.pattern[token.off:token.off+token.n], t)
	}
	if token.kind == wildAny {
		return r.any(int(token.n), t)
	}
	tch := byteAt(r.text, t)
	switch {
	case tch == 0:
		return t, wildAbortAll
	case token.kind == wildSet:
		return t + 1, wildResult(r.sets[token.off].has(tch) && !(r.pathname && tch == '/'))
	case token.kind == wildBroken:
		return t, wildAbortAll
	}
	return t, wildNoMatch
}

func (r *wildRun) literal(lit string, t int) (int, int) {
	for i := range len(lit) {
		switch tch := byteAt(r.text, t+i); {
		case tch == 0:
			return t + i, wildAbortAll
		case tch != lit[i]:
			return t + i, wildNoMatch
		}
	}
	return t + len(lit), wildMatched
}

// any matches a run of n "?", each any byte but, with pathname, "/".
func (r *wildRun) any(n, t int) (int, int) {
	for i := range n {
		switch tch := byteAt(r.text, t+i); {
		case tch == 0:
			return t + i, wildAbortAll
		case r.pathname && tch == '/':
			return t + i, wildNoMatch
		}
	}
	return t + n, wildMatched
}

func wildResult(matched bool) int {
	if matched {
		return wildMatched
	}
	return wildNoMatch
}
