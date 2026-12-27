package doctor

import (
	"bytes"
	"strings"
)

// ignorePattern is one line of a .gitignore, parsed as git's parse_path_pattern parses it (dir.c, git 2.43): its text,
// size bytes of its file's content from off, is the pattern without a leading "!" and one trailing "/", and prefix the
// length of its start before any wildcard. Its compiled form is count tokens from first in its file's rules. It holds
// no pointer, so a file of many short lines costs a few dozen bytes for each (review round 4, R4-H1).
type ignorePattern struct {
	off       int32
	size      int32
	prefix    int32
	first     int32
	count     int32
	negative  bool
	mustBeDir bool
	// noDir marks a pattern with no "/" left, which matches a path's last segment at any depth below its file.
	noDir bool
	// endsWith marks "*" followed only by literal characters, which git compares as a suffix.
	endsWith bool
	// remember marks a pattern with two or more runs of stars, whose match keeps each call's result.
	remember bool
	// literalEnd marks a pattern whose last token is a literal, so that what it matches ends in that.
	literalEnd bool
	// inner is the token, counted from first, of the longest literal between the first token and the last, or noInner. What
	// the pattern matches holds it.
	inner uint16
	// minBytes is the fewest bytes of a path the pattern's tokens can match.
	minBytes int32
}

// ignoreRules is one .gitignore or exclude content, compiled: its patterns in file order, and the tokens and byte sets
// they share, each stored once.
type ignoreRules struct {
	content  string
	patterns []ignorePattern
	tokens   []wildToken
	sets     []byteSet
	// hasOpenEnd says that some pattern ends in a *, as one that matches the whole content of a folder does.
	hasOpenEnd bool
	// source names the file in a max_ignore_steps notice, and counts the steps its patterns take.
	source *ignoreSource
}

// ignoreList is one file's rules and the folder its patterns are relative to: "" for the root, info/exclude and
// global excludes.
type ignoreList struct {
	base string
	ignoreRules
}

var utf8BOM = []byte("\xef\xbb\xbf")

// parseIgnoreFile reads content line by line as git's add_patterns_from_buffer does: a leading UTF-8 BOM is dropped, a
// line ends at LF with one CR before it removed, an empty line or one starting with "#" is skipped, a NUL ends the
// line as it ends a C string, and unescaped trailing spaces are trimmed. A line of spaces alone still becomes a
// pattern, which matches nothing, as in git. Every byte read, and every byte compiled, counts toward the run's work,
// one step for each readBytesPerStep, so the run's deadline is checked while a large file is read (review rounds 3 and
// 4); once step reports false, it stops and returns what it has.
func parseIgnoreFile(name string, content []byte, step func() bool) ignoreRules {
	text := string(bytes.TrimPrefix(content, utf8BOM))
	lines := strings.Count(text, "\n") + 1
	rules := ignoreRules{
		source: &ignoreSource{name: name}, content: text, patterns: make([]ignorePattern, 0, lines), tokens: make([]wildToken, 0, tokenBound(text, lines)),
	}
	read := readCounter{step: step}
	compiler := patternCompiler{rules: &rules, sets: map[byteSet]int32{}, read: &read}
	for start := 0; start < len(text); {
		end := strings.IndexByte(text[start:], '\n')
		if end < 0 {
			end = len(text) - start
		}
		if !read.add(end + 1) {
			break
		}
		line := text[start : start+end]
		if len(line) > 0 && line[0] != '#' {
			p := compiler.pattern(ignoreLineText(line), start)
			rules.patterns = append(rules.patterns, p)
			rules.hasOpenEnd = rules.hasOpenEnd || strings.HasSuffix(rules.text(&p), "*")
		}
		start += end + 1
	}
	rules.patterns, rules.tokens = exactly(rules.patterns), exactly(rules.tokens)
	return rules
}

// tokenBound is at least the number of tokens text, of lines lines, compiles to, and close to it: a line's tokens are
// its runs of stars, of "?", brackets, escapes and each "/" next to a star, each of which starts at one of those bytes,
// and at most one run of literal bytes after each and one more. So the file's token arena is allocated once and never
// copied while it is compiled, since one copy of a large arena is work the run's deadline cannot interrupt (review
// round 4, R4-M1), and a long plain line does not reserve a token for each byte (review round 5, R5-M1).
func tokenBound(text string, lines int) int {
	starts := strings.Count(text, "*") + strings.Count(text, "?") + strings.Count(text, "[") + strings.Count(text, "\\") +
		strings.Count(text, "*/") + strings.Count(text, "/*")
	return min(max(0, len(text)-(lines-1)), 2*starts+lines)
}

// exactly returns s in an array close to its own length, so a file's rules hold little spare capacity for the run: the
// patterns are reserved one for each line, and blank and comment lines make none (review round 5, R5-M1). It keeps an
// array with an eighth or less to spare, as copying it would cost more than the space it frees.
func exactly[T any](s []T) []T {
	if cap(s)-len(s) <= len(s)/8 {
		return s
	}
	return append([]T(nil), s...)
}

// ignoreLineText removes one CR before the line end, cuts the line at a NUL and trims trailing spaces.
func ignoreLineText(line string) string {
	line = strings.TrimSuffix(line, "\r")
	if nul := strings.IndexByte(line, 0); nul >= 0 {
		line = line[:nul]
	}
	return trimTrailingSpaces(line)
}

// pattern parses line, which starts at offset start of the file's content.
func (c *patternCompiler) pattern(line string, start int) ignorePattern {
	p := ignorePattern{}
	if strings.HasPrefix(line, "!") {
		p.negative, line, start = true, line[1:], start+1
	}
	text := line
	if strings.HasSuffix(text, "/") {
		p.mustBeDir, text = true, text[:len(text)-1]
	}
	p.off, p.size = int32(start), int32(len(text))
	c.compile(&p, strings.TrimPrefix(text, "/"))
	p.noDir = !strings.Contains(text, "/")
	p.prefix = int32(min(literalPrefixLength(line), len(text)))
	p.endsWith = strings.HasPrefix(line, "*") && literalPrefixLength(line[1:]) == len(line)-1
	return p
}

// literalPrefixLength is how many bytes of s come before its first wildcard or backslash (git's simple_length).
func literalPrefixLength(s string) int {
	if i := strings.IndexAny(s, "*?[\\"); i >= 0 {
		return i
	}
	return len(s)
}

// text returns p's text.
func (rules *ignoreRules) text(p *ignorePattern) string {
	return rules.content[p.off : p.off+p.size]
}
