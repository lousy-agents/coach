package doctor

import (
	"bytes"
	"strings"
)

// startsPath reports whether path starts as Claude Code needs: with an ASCII letter or digit, ., _ or -, with ~/, or with
// / and something after it.
func startsPath(path []byte) bool {
	path, _, _ = bytes.Cut(path, []byte{'#'})
	switch {
	case len(path) == 0:
		return false
	case path[0] == '/':
		return len(path) > 1
	case path[0] == '~':
		return len(path) > 1 && path[1] == '/'
	}
	return isASCIIAlphanumeric(path[0]) || path[0] == '.' || path[0] == '_' || path[0] == '-'
}

// add reads the token at span and keeps it.
func (s *importScan) add(prose markdownProse, span tokenSpan) {
	token := importToken{hidden: span.hidden, readIn: span.readIn}
	token.readTarget(prose.text[span.start+1 : span.end])
	end := span.end
	if !span.hidden && span.toEnd > span.end && span.toEnd-span.start <= maxImportTargetBytes {
		s.charge(span.toEnd - span.start)
		if whole := withoutMarks(importPath(prose.text[span.start+1 : span.toEnd])); goesOnPastBackslash(whole, token.target) {
			end, token.uncut = span.toEnd, keptPath(whole)
		}
	}
	s.keep(s.placed(token, prose, span.start, end))
}

// placed returns token, which is prose.text[from:end], with where it stands in the file and what is written there.
func (s *importScan) placed(token importToken, prose markdownProse, from, end int) importToken {
	start := prose.inFile(from)
	written := s.text[start : prose.inFile(end-1)+1]
	token.length, token.written = len(written), bytes.Clone(written[:quotedLength(len(written))])
	token.line, token.column = s.positionOf(start)
	if token.line == 1 {
		token.column -= len(s.text) - len(withoutBOM(s.text))
	}
	return token
}

// goesOnPastBackslash reports whether whole, a token's path as it would be if a backslash did not end it, clearly is one
// and has more than backslashes after target, where Claude Code ends it.
func goesOnPastBackslash(whole []byte, target string) bool {
	return len(bytes.TrimRight(whole, `\`)) > len(target) && looksLikePath(whole) && !holdsOtherSign(withoutDrive(whole))
}

// keep keeps token, in place of the last one when that is the same import, found in the whole text of a list item.
func (s *importScan) keep(token importToken) {
	if !token.hidden {
		s.mentions++
	}
	if last := len(s.found.tokens) - 1; last >= 0 && s.found.tokens[last].isAlso(token) {
		s.found.tokens[last] = token
		return
	}
	s.found.tokens = append(s.found.tokens, token)
}

func (t importToken) isAlso(other importToken) bool {
	return t.line == other.line && t.column == other.column && t.target == other.target
}

// readTarget sets the fields of token that say what path, a token's text after its @, names.
func (t *importToken) readTarget(path []byte) {
	target := withoutMDMarks(importPath(path))
	name := target
	if unmarked := withoutMarks(target); !endsInMD(target) && len(unmarked) < len(target) {
		name = bytes.TrimRight(unmarked, " ")
		t.unmarked = keptPath(name)
	}
	target, name = bytes.TrimRight(target, " "), bytes.TrimRight(name, " ")
	t.looksLikePath, t.namesFolder = looksLikePath(target) || hasTextExtension(name), namesFolder(name)
	t.meaning = meaningOfMissing(name)
	t.tooLong = len(target) > maxImportTargetBytes
	t.target = keptPath(target)
	t.starts = append(pathStarts(path, false), bareStart(path, false)...)
	t.beforeColon = startBeforeColon(path)
}

// withoutMDMarks returns path without the punctuation after a name that ends in .md, which Claude Code leaves out.
func withoutMDMarks(path []byte) []byte {
	if unmarked := withoutMarks(path); endsInMD(unmarked) {
		return unmarked
	}
	return path
}

// importPath returns the path a token's text names: without a #fragment, and with each backslash and space read as a
// space.
func importPath(written []byte) []byte {
	path, _, _ := bytes.Cut(written, []byte{'#'})
	return bytes.ReplaceAll(path, []byte(`\ `), []byte(" "))
}

// keptPath copies as much of path as the run needs: all of one it can look up, and what a report can quote of a longer
// one.
func keptPath(path []byte) string {
	if len(path) > maxImportTargetBytes {
		path = path[:quotedLength(len(path))]
	}
	return strings.Clone(string(path))
}
