package doctor

import (
	"bytes"
	"strings"
)

// unsupportedKeyStarts are first characters that make a key quoted, complex, anchored, aliased or tagged, or that
// YAML reserves or does not let a plain key start with.
const unsupportedKeyStarts = "\"'[{&*!@`|>,]}"

// keyLine reads "key: value". A key the library reads takes its value from this line or from a block list below it;
// the value of any other key is skipped unread, control characters included (review round 1, M1).
func (p *frontmatterParser) keyLine(start, end int) {
	line := p.text[start:end]
	if strings.IndexByte(unsupportedKeyStarts, line[0]) >= 0 || (line[0] == '?' && (len(line) == 1 || isSpaceOrTab(line[1]))) {
		p.fail(start, ReasonUnsupportedKey)
		return
	}
	separator := keySeparator(line)
	if bad := p.controlByte(start, start+max(separator, 0)); bad >= 0 || separator < 0 {
		p.failKeyText(start, end, bad)
		return
	}
	key := string(bytes.TrimRight(line[:separator], " \t"))
	switch {
	case key == "<<":
		p.fail(start, ReasonUnsupportedKey)
	case p.seen[key]:
		p.fail(start, ReasonDuplicateKey)
	default:
		p.closeKey()
		p.seen[key] = true
		p.current, p.reading = key, isReadKey(key)
		if p.reading {
			p.keyValue(start+separator+1, end)
		}
	}
}

// failKeyText reports a margin line that is not a key: at its first control character, bad, if it has one, and
// otherwise as a plain scalar where the mapping should be.
func (p *frontmatterParser) failKeyText(start, end, bad int) {
	if bad < 0 {
		bad = p.controlByte(start, end)
	}
	if bad >= 0 {
		p.fail(bad, ReasonControlCharacter)
		return
	}
	p.fail(start, ReasonNotAMapping)
}

// keySeparator returns the index of the colon that ends a key: the first one followed by a space, a tab or the end of
// the line, before any comment. It returns -1 for a line with none, which is a plain scalar, not a key.
func keySeparator(line []byte) int {
	for i, c := range line {
		switch {
		case c == '#' && i > 0 && isSpaceOrTab(line[i-1]):
			return -1
		case c == ':' && (i+1 == len(line) || isSpaceOrTab(line[i+1])):
			return i
		}
	}
	return -1
}

// isItemLine reports a line that starts a block list item: a dash followed by a space, a tab or the end of the line.
func isItemLine(line []byte) bool {
	return len(line) > 0 && line[0] == '-' && (len(line) == 1 || isSpaceOrTab(line[1]))
}
