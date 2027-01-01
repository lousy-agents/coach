package noshow

import "strings"

// matchesPathname is git's match_pathname as of git 2.52. It compares the literal start of the pattern first, then
// matches the whole pattern, which agrees with git 2.52 giving wildmatch the rest with the last byte of that start
// kept: a "**" right after a literal, as in "a**/b", acts as "*". Git 2.43 to 2.51 gave wildmatch the rest alone, which
// made that "**" match across folders, against git's own documentation; noshow follows the fixed behaviour. name is the
// path below the folder the patterns are relative to.
func (rules *ignoreRules) matchesPathname(p *ignorePattern, name string, matching *ignoreMatching) bool {
	text, prefix := rules.text(p), int(p.prefix)
	if strings.HasPrefix(text, "/") {
		text, prefix = text[1:], prefix-1
	}
	if prefix > 0 {
		if prefix > len(name) || text[:prefix] != name[:prefix] {
			return false
		}
		if len(text) == prefix && len(name) == prefix {
			return true
		}
	}
	return rules.wildMatches(p, name, true, matching)
}

// wildMatches reports whether text matches p, compiled in rules. matching counts each step of the match and says whether
// the run may go on; once it says no, the match fails.
func (rules *ignoreRules) wildMatches(p *ignorePattern, text string, pathname bool, matching *ignoreMatching) bool {
	pattern := rules.text(p)
	if pattern[0] == '/' {
		pattern = pattern[1:]
	}
	if !rules.mayMatch(p, pattern, text, matching) {
		return false
	}
	r := &wildRun{
		tokens: rules.tokens[p.first : p.first+p.count], sets: rules.sets, pattern: pattern,
		text: text, pathname: pathname, matching: matching,
	}
	if p.remember {
		r.memo = matching.newMemo(len(r.tokens), len(text))
	}
	return r.match(0, 0) == wildMatched
}

// relativeTo returns path below the folder base, "" being the root, and whether path lies below it at all.
func relativeTo(path, base string) (string, bool) {
	if base == "" {
		return path, path != ""
	}
	return path[min(len(base)+1, len(path)):], isBelow(path, base)
}
