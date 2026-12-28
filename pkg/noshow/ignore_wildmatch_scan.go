package noshow

import "strings"

// starScan tries each place in the text from t0 where the tokens from rest could start, as git's dowild does, giving
// up on the whole match, or back to an outer "**", as soon as no later place can match.
func (r *wildRun) starScan(rest, t0 int, matchSlash bool) int {
	first := r.tokens[rest]
	for t := t0; t < len(r.text); t++ {
		if t = r.nextStart(first, t, matchSlash); t < 0 {
			return wildAbortFor(matchSlash)
		}
		matched := r.match(rest, t)
		switch {
		case matched != wildNoMatch && (!matchSlash || matched != wildAbortToStarStar):
			return matched
		case matched == wildNoMatch && !matchSlash && r.text[t] == '/':
			return wildAbortToStarStar
		}
	}
	return wildAbortAll
}

// nextStart returns where a token could start matching at or after t: t itself for anything but a literal no "\"
// escapes, and otherwise the next place the text holds that byte, not looking past a "/" unless matchSlash, or -1.
func (r *wildRun) nextStart(first wildToken, t int, matchSlash bool) int {
	if first.kind != wildLiteral || first.escaped {
		return t
	}
	at := strings.IndexByte(r.text[t:], r.pattern[first.off])
	if at < 0 || !matchSlash && strings.Contains(r.text[t:t+at], "/") {
		return -1
	}
	return t + at
}

func wildAbortFor(matchSlash bool) int {
	if matchSlash {
		return wildAbortAll
	}
	return wildAbortToStarStar
}
