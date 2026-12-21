package doctor

import "strings"

// Results of one step of wildmatch, as git's wildmatch.c names them. The two aborts let a "*" give up as soon as the
// rest of the text can never match, which keeps a pattern with many stars from costing more than the lengths of the
// pattern and the text multiplied.
const (
	wildMatched = iota
	wildNoMatch
	wildAbortAll
	wildAbortToStarStar
)

// byteAt is s[i], or 0 past its end, as a C string reads its terminator. Patterns and paths hold no NUL.
func byteAt(s string, i int) byte {
	if i < len(s) {
		return s[i]
	}
	return 0
}

// wildRun is one match of a compiled pattern against a text, as git's wildmatch does it without case folding
// (core.ignoreCase is false). With pathname, "*", "?" and a bracket do not match "/", and "**" standing alone between
// slashes matches any number of folders. It compares bytes and never normalizes. Git's dowild retries the rest of the
// pattern at each place a star could end, which for a chain of stars costs time exponential in their number;
// remembering each call's result by the token and the text place it starts at bounds the calls by the two lengths
// multiplied. Each call counts one step of the run, and a call moves through the tokens only as it moves through the
// text, so no call reads more than the text's length of pattern.
type wildRun struct {
	tokens   []wildToken
	sets     []byteSet
	pattern  string
	text     string
	pathname bool
	step     func() bool
	seen     map[[2]int]int
}

// wildMatches reports whether text matches p, compiled in rules. step counts each step of the match and reports
// whether the run may go on; once it reports false, the match fails.
func (rules *ignoreRules) wildMatches(p ignorePattern, text string, pathname bool, step func() bool) bool {
	if len(text) < int(p.minBytes) {
		if step != nil {
			step()
		}
		return false
	}
	r := &wildRun{
		tokens: rules.tokens[p.first : p.first+p.count], sets: rules.sets, pattern: strings.TrimPrefix(rules.text(p), "/"),
		text: text, pathname: pathname, step: step,
	}
	if p.remember {
		r.seen = map[[2]int]int{}
	}
	return r.match(0, 0) == wildMatched
}

// match is one call of git's dowild from token p and text place t. Its result depends only on the two.
func (r *wildRun) match(p, t int) int {
	if r.step != nil && !r.step() {
		return wildAbortAll
	}
	if r.seen == nil {
		return r.matchFrom(p, t)
	}
	key := [2]int{p, t}
	if result, ok := r.seen[key]; ok {
		return result
	}
	result := r.matchFrom(p, t)
	r.seen[key] = result
	return result
}

// matchFrom goes on with one call of git's dowild from token p and text place t.
func (r *wildRun) matchFrom(p, t int) int {
	for ; p < len(r.tokens); p++ {
		token := r.tokens[p]
		if token.kind == wildStars {
			return r.star(p, t)
		}
		var result int
		if t, result = r.one(token, t); result != wildMatched {
			return result
		}
	}
	if t < len(r.text) {
		return wildNoMatch
	}
	return wildMatched
}
