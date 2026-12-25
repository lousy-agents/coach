package doctor

import "slices"

// frontmatterKeys are the keys the library reads from frontmatter. Every other key's value is skipped unread
// (docs/doctor/spec.md, "Frontmatter").
var frontmatterKeys = []string{"applyTo", "see", "references", "requires"}

// frontmatter is what the library keeps from a file's frontmatter: only what the report copies, so a long list costs
// no more than the values the report holds (review round 1, M3). references is dropped once the file's references are
// checked.
type frontmatter struct {
	// applyTo holds applyTo's values as the report copies them, when hasApplyTo is true: the key gave a string or a
	// list, possibly empty.
	applyTo    applyToValues
	hasApplyTo bool
	// references holds the values of see, references and requires, in the order the file gives them.
	references []frontmatterString
	// end is where the line after the one that closes it starts.
	end int
	// problem is the first point that does not parse; when it is found, only end is kept beside it.
	problem frontmatterProblem
}

// frontmatterString is one string a key gives: its decoded bytes, and where it starts and ends in the text, quotes
// included. A quoted string's text holds at most its first quotedKeepBytes bytes.
type frontmatterString struct {
	text        []byte
	offset, end int
}

// frontmatterProblem is where frontmatter stops parsing, as an offset in the text, and why. The zero value is no
// problem.
type frontmatterProblem struct {
	offset int
	reason NoticeReason
}

func (p frontmatterProblem) found() bool { return p.reason != "" }

// parseFrontmatter reads the frontmatter at the start of text, which holds no BOM, and reports whether there is one:
// an opening line of --- and a later line that starts with ---, each followed by nothing but spaces and tabs. It calls
// tick once for each line and each item it reads, and stops, keeping nothing, when tick returns false.
func parseFrontmatter(text []byte, tick func() bool) (frontmatter, bool) {
	if len(text) == 0 {
		return frontmatter{}, false
	}
	opening := lineAt(text, 0)
	if !isDelimiterLine(text[opening.start:opening.end]) {
		return frontmatter{}, false
	}
	closing, found := findClosingLine(text, opening.next, tick)
	if !found {
		return frontmatter{}, false
	}
	p := newFrontmatterParser(text, tick)
	for start := opening.next; start < closing.start && p.going(); {
		line := lineAt(text, start)
		p.line(line.start, line.end)
		start = line.next
	}
	if p.going() && !isDelimiterLine(text[closing.start:closing.end]) {
		p.fail(closing.start+len("---"), ReasonDocumentMarker)
	}
	read := p.result()
	read.end = closing.next
	return read, true
}

// findClosingLine returns the first line from start on that starts with ---, even with other text after it, as the
// TypeScript doctor ends frontmatter there. It calls tick for each line, and finds none once tick returns false.
func findClosingLine(text []byte, start int, tick func() bool) (textLine, bool) {
	for start < len(text) && tick() {
		line := lineAt(text, start)
		if hasPrefixAt(text, line, "---") {
			return line, true
		}
		start = line.next
	}
	return textLine{}, false
}

func hasPrefixAt(text []byte, line textLine, prefix string) bool {
	return line.end-line.start >= len(prefix) && string(text[line.start:line.start+len(prefix)]) == prefix
}

// isDelimiterLine reports a line of --- followed by nothing but spaces and tabs.
func isDelimiterLine(line []byte) bool {
	return len(line) >= 3 && string(line[:3]) == "---" && onlySpacesAndTabs(line[3:])
}

func onlySpacesAndTabs(b []byte) bool {
	for _, c := range b {
		if c != ' ' && c != '\t' {
			return false
		}
	}
	return true
}

func isReadKey(key string) bool {
	return slices.Contains(frontmatterKeys, key)
}
