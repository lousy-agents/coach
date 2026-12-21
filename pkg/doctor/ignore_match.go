package doctor

import "strings"

// lastMatch returns the last pattern of list that matches path, as git's last_matching_pattern_from_list does: a
// pattern with no "/" matches the path's last segment, any other matches the path below the list's base folder, and
// a pattern ending in "/" matches only a folder. tried counts each pattern tried, and each step of a wildcard match,
// so the walk can count the work and stop inside a long match.
func (list ignoreList) lastMatch(path string, isDir bool, tried func() bool) (ignorePattern, bool) {
	basename := path[strings.LastIndexByte(path, '/')+1:]
	for i := len(list.patterns) - 1; i >= 0; i-- {
		if !tried() {
			return ignorePattern{}, false
		}
		p := list.patterns[i]
		if p.mustBeDir && !isDir {
			continue
		}
		if list.matches(p, path, basename, tried) {
			return p, true
		}
	}
	return ignorePattern{}, false
}

func (list ignoreList) matches(p ignorePattern, path, basename string, step func() bool) bool {
	if p.noDir {
		return list.matchesBasename(p, basename, step)
	}
	return list.matchesPathname(p, path, step)
}

// matchesBasename is git's match_basename.
func (list ignoreList) matchesBasename(p ignorePattern, basename string, step func() bool) bool {
	switch {
	case p.prefix == p.size:
		return list.text(p) == basename
	case p.endsWith:
		return strings.HasSuffix(basename, list.text(p)[1:])
	}
	return list.wildMatches(p, basename, false, step)
}
