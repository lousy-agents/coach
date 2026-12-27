package doctor

import "slices"

// ignoreFrames are the .gitignore files on the path from the root to the folder an entry sits in, the deepest last.
// Each folder gets its own slice, so adding a folder's file never changes its parent's frames.
type ignoreFrames []ignoreList

// withList returns frames with list added below them, or frames itself when list has no pattern.
func (frames ignoreFrames) withList(list ignoreList) ignoreFrames {
	if len(list.patterns) == 0 {
		return frames
	}
	return append(slices.Clip(frames), list)
}

// builtinIgnore is the built-in matcher's rules beside the tree's own .gitignore files: info/exclude, then global
// excludes, which rank below every .gitignore, in that order (git's EXC_FILE group, read last to first).
type builtinIgnore struct {
	excludes []ignoreList
	matching *ignoreMatching
}

func newBuiltinIgnore(in IgnoreInput, step func() bool, spend func(*ignoreSource, int) bool) builtinIgnore {
	b := builtinIgnore{matching: &ignoreMatching{spend: spend}}
	if excludeGiven(in.InfoExclude) {
		b.excludes = append(b.excludes, ignoreList{ignoreRules: parseIgnoreFile(ignoreSourceInfoExclude, in.InfoExclude, step)})
	}
	if excludeGiven(in.GlobalExcludes) {
		b.excludes = append(b.excludes, ignoreList{ignoreRules: parseIgnoreFile(ignoreSourceGlobalExcludes, in.GlobalExcludes, step)})
	}
	return b
}

// ignored decides path against the frames of the folder it sits in, deepest first, then the excludes: the first list
// whose last matching pattern decides it wins, and a negated pattern means not ignored. It does not look at the
// folders above path, which the walk never enters once one is ignored.
func (b builtinIgnore) ignored(frames ignoreFrames, path string, isDir bool) bool {
	p, found := b.lastMatch(frames, path, isDir)
	return found && !p.negative
}

// decidingPattern is the pattern that decides a path, and the rank of its file, which is higher for one that git reads
// before another.
type decidingPattern struct {
	ignorePattern
	rank int
}

// outranks reports a pattern that git goes by where other matches too: one of a file that ranks higher, or a later one
// of the same file.
func (p decidingPattern) outranks(other decidingPattern) bool {
	return p.rank > other.rank || p.rank == other.rank && p.off > other.off
}

// lastMatch returns the pattern that decides path, and false when none matches it.
func (b builtinIgnore) lastMatch(frames ignoreFrames, path string, isDir bool) (decidingPattern, bool) {
	for i := len(frames) - 1; i >= 0; i-- {
		if p, found := frames[i].lastMatch(path, isDir, b.matching); found {
			return decidingPattern{ignorePattern: p, rank: i}, true
		}
	}
	for i, list := range b.excludes {
		if p, found := list.lastMatch(path, isDir, b.matching); found {
			return decidingPattern{ignorePattern: p, rank: -1 - i}, true
		}
	}
	return decidingPattern{}, false
}
