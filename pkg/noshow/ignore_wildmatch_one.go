package noshow

import "strings"

// one matches a token that is not a run of stars against the text at t, and returns where the text goes on. A
// text that ends inside a literal aborts and one that differs before does not match, as when git's dowild compares them one
// byte at a time.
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
	rest := r.text[t:]
	switch {
	case strings.HasPrefix(rest, lit):
		return t + len(lit), wildMatched
	case strings.HasPrefix(lit, rest):
		return t, wildAbortAll
	}
	return t, wildNoMatch
}

// any matches a run of n "?", each any byte but, with pathname, "/".
func (r *wildRun) any(n, t int) (int, int) {
	rest := r.text[t:]
	switch {
	case r.pathname && strings.Contains(rest[:min(n, len(rest))], "/"):
		return t, wildNoMatch
	case len(rest) < n:
		return t, wildAbortAll
	}
	return t + n, wildMatched
}

func wildResult(matched bool) int {
	if matched {
		return wildMatched
	}
	return wildNoMatch
}
