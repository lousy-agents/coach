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
}

func newBuiltinIgnore(in IgnoreInput, step func() bool) builtinIgnore {
	b := builtinIgnore{}
	if excludeGiven(in.InfoExclude) {
		b.excludes = append(b.excludes, ignoreList{ignoreRules: parseIgnoreFile(in.InfoExclude, step)})
	}
	if excludeGiven(in.GlobalExcludes) {
		b.excludes = append(b.excludes, ignoreList{ignoreRules: parseIgnoreFile(in.GlobalExcludes, step)})
	}
	return b
}

// ignored decides path against the frames of the folder it sits in, deepest first, then the excludes: the first list
// whose last matching pattern decides it wins, and a negated pattern means not ignored. It does not look at the
// folders above path, which the walk never enters once one is ignored. tried counts each pattern tried and reports
// whether the walk may go on.
func (b builtinIgnore) ignored(frames ignoreFrames, path string, isDir bool, tried func() bool) bool {
	for i := len(frames) - 1; i >= 0; i-- {
		if p, found := frames[i].lastMatch(path, isDir, tried); found {
			return !p.negative
		}
	}
	for _, list := range b.excludes {
		if p, found := list.lastMatch(path, isDir, tried); found {
			return !p.negative
		}
	}
	return false
}
