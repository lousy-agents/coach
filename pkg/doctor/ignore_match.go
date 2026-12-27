package doctor

import "strings"

// lastMatch returns the last pattern of list that matches path, as git's last_matching_pattern_from_list does: a
// pattern with no "/" matches the path's last segment, any other matches the path below the list's base folder, and
// a pattern ending in "/" matches only a folder. matching counts each pattern tried and each step of a wildcard match, and
// can stop inside a long one; then no pattern is found.
func (list ignoreList) lastMatch(path string, isDir bool, matching *ignoreMatching) (ignorePattern, bool) {
	matching.begin(list.source)
	basename := path[strings.LastIndexByte(path, '/')+1:]
	name, below := relativeTo(path, list.base)
	for i := len(list.patterns) - 1; i >= 0 && matching.step(); i-- {
		p := &list.patterns[i]
		if p.mustBeDir && !isDir {
			continue
		}
		if p.noDir && list.matchesBasename(p, basename, matching) || !p.noDir && below && list.matchesPathname(p, name, matching) {
			return *p, matching.settle()
		}
	}
	matching.settle()
	return ignorePattern{}, false
}

// matchesBasename is git's match_basename.
func (rules *ignoreRules) matchesBasename(p *ignorePattern, basename string, matching *ignoreMatching) bool {
	switch {
	case p.prefix == p.size:
		return rules.text(p) == basename
	case p.endsWith:
		return strings.HasSuffix(basename, rules.text(p)[1:])
	}
	return rules.wildMatches(p, basename, false, matching)
}
