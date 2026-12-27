package doctor

import "slices"

// missingFate is what the run knows of why a path is missing.
type missingFate int8

const (
	missingUnexplained missingFate = iota
	// missingExcused marks a path no clone need hold, in a folder the walk skips by name or in a submodule.
	missingExcused
	// missingIgnored marks one an ignore rule matches, and missingUndecided one that the run cannot decide, which a notice
	// already says.
	missingIgnored
	missingUndecided
	// missingKept marks one that a ! pattern takes out of what the ignore rules match.
	missingKept
)

// mayBeIgnored reports a path that no finding says is missing by mistake, since git ignores it or may.
func (f missingFate) mayBeIgnored() bool { return f == missingIgnored || f == missingUndecided }

// fateOf decides a missing target by the last pattern that matches it as a file, as a folder, and then as git answers
// for the target with a / after it: a pattern whose last segment is * or **, such as logs/*, matches that, and then no
// clone holds anything in the folder (consensus panel round 19, Q1). Where a ! pattern keeps the target as a file, that
// last answer counts only if its pattern outranks the ! one: under * and then !*.md, git's answer for docs/a.md/ is that
// * ignores it, though it keeps docs/a.md (review round 3, R3-L1).
func (b builtinIgnore) fateOf(frames ignoreFrames, target string) missingFate {
	asFile, kept := b.lastMatch(frames, target, false)
	switch {
	case kept && !asFile.negative, b.ignored(frames, target, true):
		return missingIgnored
	case b.ignoresContent(frames, target, asFile, kept):
		return missingIgnored
	case kept:
		return missingKept
	}
	return missingUnexplained
}

// ignoresContent reports whether a pattern matches the whole content of the folder at target, and outranks keeper, the !
// pattern that keeps target itself, when kept says that one does.
func (b builtinIgnore) ignoresContent(frames ignoreFrames, target string, keeper decidingPattern, kept bool) bool {
	if !b.hasOpenEnd(frames) {
		return false
	}
	content, found := b.lastMatch(frames, target+"/", false)
	return found && !content.negative && (!kept || content.outranks(keeper))
}

// hasOpenEnd reports whether a pattern that applies could match the whole content of a folder, which few ignore files
// hold, so the others are not read a third time.
func (b builtinIgnore) hasOpenEnd(frames ignoreFrames) bool {
	open := func(list ignoreList) bool { return list.hasOpenEnd }
	return slices.ContainsFunc(frames, open) || slices.ContainsFunc(b.excludes, open)
}
