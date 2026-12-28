package noshow

import (
	"bytes"
	"strings"
)

// htmlBlock is an open HTML block other than a comment or one of verbatimTags: it ends with the line that holds closing,
// or, with untilBlank, at a blank line.
type htmlBlock struct {
	closing    []byte
	untilBlank bool
}

func (h htmlBlock) endsOn(text []byte) bool {
	return !h.untilBlank && bytes.Contains(text, h.closing)
}

// goesOnHTML reports whether line goes on the open HTML block that a blank line ends, and keeps it.
func (b *markdownBlocks) goesOnHTML(line markdownLine) bool {
	if line.isBlank() {
		return false
	}
	if b.underlinesHTML(line) {
		return true
	}
	b.paragraph = withLine(b.paragraph, line)
	return true
}

// blockTags are the HTML tags whose start or end tag opens an HTML block whatever follows it on its line (CommonMark
// 0.31, HTML block kind 6).
var blockTags = newNameSet(`address article aside base basefont blockquote body caption center col colgroup dd details
	dialog dir div dl dt fieldset figcaption figure footer form frame frameset h1 h2 h3 h4 h5 h6 head header hr html iframe
	legend li link main menu menuitem nav noframes ol optgroup option p param search section summary table tbody td tfoot th
	thead title tr track ul`)

func newNameSet(names string) map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Fields(names) {
		set[name] = true
	}
	return set
}

// opensOtherHTML reports whether text opens an HTML block the scanner is to skip, one that is neither a comment nor one of
// verbatimTags, and notes how it ends. Any but one of blockTags opens none in a paragraph, unless that is a list item's,
// and a tag does only alone on its line. inside is as in opensLeaf.
func (b *markdownBlocks) opensOtherHTML(text []byte, inside int) bool {
	if !b.asClaude || len(text) < 2 || text[0] != '<' {
		return false
	}
	switch interrupts := b.leaf == leafParagraph && !b.isInItem(inside); {
	case startsWithBlockTag(text):
		b.html = htmlBlock{untilBlank: true}
	case interrupts:
		return false
	case text[1] == '?':
		b.html = htmlBlock{closing: []byte("?>")}
	case bytes.HasPrefix(text, cdataOpening):
		b.html = htmlBlock{closing: []byte("]]>")}
	case text[1] == '!' && len(text) > 2 && isASCIILetter(text[2]):
		b.html = htmlBlock{closing: []byte(">")}
	case isLoneTag(text):
		b.html = htmlBlock{untilBlank: true}
	default:
		return false
	}
	return true
}

// startsWithBlockTag reports text that starts with the start of a start or end tag of one of blockTags.
func startsWithBlockTag(text []byte) bool {
	name := tagNameAt(text)
	if !blockTags[strings.ToLower(string(name))] {
		return false
	}
	after := text[bytes.IndexByte(text, name[0])+len(name):]
	return len(after) == 0 || after[0] == ' ' || after[0] == '>' || bytes.HasPrefix(after, []byte("/>"))
}

// isLoneTag reports a whole start or end tag with nothing but spaces and tabs after it. To Claude Code, one whose name only
// starts like one of verbatimTags, such as <preferences>, is none, nor is one with a tab in it or an end tag with a colon.
func isLoneTag(text []byte) bool {
	length := htmlTagLength(text)
	if length == 0 || !isBlankText(text[length:]) || verbatimTagAt(tagNameAt(text)) > 0 {
		return false
	}
	tag := text[:length]
	return bytes.IndexByte(tag, '\t') < 0 && (tag[1] != '/' || bytes.IndexByte(tag, ':') < 0)
}

// tagNameAt returns the name of the tag that text, which starts with a <, starts with, or nothing.
func tagNameAt(text []byte) []byte {
	start := 1
	if start < len(text) && text[start] == '/' {
		start++
	}
	return text[start : start+tagNameLength(text[start:])]
}

// tagNameLength counts a _ as part of a tag's name, as in <code_style>, which CommonMark does not and Claude Code does.
func tagNameLength(text []byte) int {
	if len(text) == 0 || !isASCIILetter(text[0]) {
		return 0
	}
	length := 1
	for length < len(text) && (isASCIIAlphanumeric(text[length]) || text[length] == '-' || text[length] == '_') {
		length++
	}
	return length
}
