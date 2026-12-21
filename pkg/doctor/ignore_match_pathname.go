package doctor

import "strings"

// matchesPathname is git's match_pathname as of git 2.52. It compares the literal start of the pattern first, then
// matches the whole pattern, which agrees with git 2.52 giving wildmatch the rest with the last byte of that start
// kept: a "**" right after a literal, as in "a**/b", acts as "*". Git 2.43 to 2.51 gave wildmatch the rest alone, which
// made that "**" match across folders, against git's own documentation; doctor follows the fixed behaviour.
func (list ignoreList) matchesPathname(p ignorePattern, path string, step func() bool) bool {
	text, prefix := list.text(p), int(p.prefix)
	if strings.HasPrefix(text, "/") {
		text, prefix = text[1:], prefix-1
	}
	name, below := relativeTo(path, list.base)
	if !below {
		return false
	}
	if prefix > 0 {
		if prefix > len(name) || text[:prefix] != name[:prefix] {
			return false
		}
		if len(text) == prefix && len(name) == prefix {
			return true
		}
	}
	return list.wildMatches(p, name, true, step)
}

// relativeTo returns path below the folder base, "" being the root, and whether path lies below it at all.
func relativeTo(path, base string) (string, bool) {
	if base == "" {
		return path, path != ""
	}
	return path[min(len(base)+1, len(path)):], isBelow(path, base)
}
