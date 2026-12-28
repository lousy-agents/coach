package noshow

import (
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow/internal/claudefront"
)

// patternStatus says why pattern matches none, or hardly any, of the files it is meant for, by how it is written alone, or ""
// when nothing about it says so. Where several reasons hold, the first is the one whose advice ends the others too.
func patternStatus(pattern claudefront.Pattern) keyStatus {
	switch part := pattern.Part; {
	case part.ClosesList, part.OpensList && openBracketReach(pattern.Text) != reachesAll:
		return keyListBracket
	case hasOuterQuote(part.Text, "“‘", "”’"):
		return keyCurlyQuote
	case hasOuterQuote(part.Text, `"'`, `"'`):
		return keyInnerQuote
	case strings.ContainsAny(pattern.Whole, "\r\n"):
		return keySeveralLines
	case part.MayHoldComment && holdsComment(pattern.Whole):
		return keyTakenComment
	case strings.HasPrefix(pattern.Whole, "./"):
		return keyLeadingDot
	case goesUp(pattern.Whole):
		return keyParentFolder
	case isSeveralPatterns(pattern.Whole):
		return keySeveralSpaced
	}
	return ""
}

// goesUp reports a folder named .. in pattern, which only leads out of the folder that Claude Code compares paths in. After a !
// it does no harm.
func goesUp(pattern string) bool {
	return strings.Contains(pattern, "..") && pattern[0] != '!' && slices.Contains(strings.Split(pattern, "/"), "..")
}

// holdsComment reports a # after white space in pattern that opens a comment. One with a letter right after it may be part of
// a name, as in **/Sprint #4/*.md, unless the name before it holds a star, and one with a digit always may.
func holdsComment(pattern string) bool {
	hasStar := false // since the last slash
	for i := range len(pattern) {
		switch pattern[i] {
		case '/':
			hasStar = false
		case '*':
			hasStar = true
		case '#':
			if i > 0 && isSpaceOrTab(pattern[i-1]) && opensComment(pattern[i+1:], hasStar) {
				return true
			}
		}
	}
	return false
}

// opensComment reports whether a # after white space with after behind it opens a comment.
func opensComment(after string, hasStar bool) bool {
	return after == "" || isSpaceOrTab(after[0]) || hasStar && !isASCIIDigit(after[0])
}

// isSeveralPatterns reports white space between what are patterns of their own: each starts with **/, or with a star and ends
// in a name with an extension. A name may hold white space too, as in "* *.md" or **/Screenshot *.png.
func isSeveralPatterns(pattern string) bool {
	if !strings.HasPrefix(pattern, "*") || !strings.Contains(pattern, " *") {
		return false
	}
	parts := strings.Fields(pattern)
	return !slices.ContainsFunc(parts, func(part string) bool { return !strings.HasPrefix(part, "**/") }) ||
		!slices.ContainsFunc(parts, func(part string) bool { return !strings.HasPrefix(part, "*") || !endsInExtension(part) })
}

// endsInExtension reports a dot in the last name of path with a letter, or a class of letters, after it.
func endsInExtension(path string) bool {
	name := path[strings.LastIndexByte(path, '/')+1:]
	for i := range len(name) - 1 {
		if next := name[i+1]; name[i] == '.' && (next == '[' || isASCIILetter(next)) {
			return true
		}
	}
	return false
}
