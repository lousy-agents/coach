package doctor

import "strings"

// star matches the run of stars at token p, and what follows it, against the text from t.
func (r *wildRun) star(p, t int) int {
	rest := p + 1
	matchSlash := !r.pathname
	if r.tokens[p].stars > 1 {
		matchSlash = r.tokens[p].alone
		if matchSlash && r.plainSlashAt(rest) && r.match(rest+1, t) == wildMatched {
			return wildMatched
		}
	}
	switch {
	case rest == len(r.tokens):
		if !matchSlash && strings.Contains(r.text[t:], "/") {
			return wildNoMatch
		}
		return wildMatched
	case !matchSlash && r.plainSlashAt(rest):
		slash := strings.IndexByte(r.text[t:], '/')
		if slash < 0 {
			return wildNoMatch
		}
		return r.matchFrom(rest+1, t+slash+1)
	}
	return r.starScan(rest, t, matchSlash)
}

// plainSlashAt reports a "/" no "\" escapes at token p.
func (r *wildRun) plainSlashAt(p int) bool {
	if p >= len(r.tokens) {
		return false
	}
	t := r.tokens[p]
	return t.kind == wildLiteral && !t.escaped && t.n == 1 && r.pattern[t.off] == '/'
}
