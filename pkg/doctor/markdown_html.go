package doctor

import (
	"bytes"
	"strings"
)

// verbatimTags are the HTML tags whose block CommonMark ends only at an end tag, whatever is in it, blank lines
// included, and never reads as Markdown.
var verbatimTags = [][]byte{[]byte("pre"), []byte("script"), []byte("style"), []byte("textarea")}

// opensVerbatimHTML reports text that starts with the start tag of one of verbatimTags, in any case.
func opensVerbatimHTML(text []byte) bool {
	if len(text) == 0 || text[0] != '<' {
		return false
	}
	tag := verbatimTagAt(text[1:])
	if tag == 0 {
		return false
	}
	after := text[1+tag:]
	return len(after) == 0 || isSpaceOrTab(after[0]) || after[0] == '>'
}

// verbatimClosing returns the end tag of the start tag of one of verbatimTags that text starts with, in lower case.
func verbatimClosing(text []byte) []byte {
	return []byte("</" + strings.ToLower(string(text[1:1+verbatimTagAt(text[1:])])) + ">")
}

// closesVerbatim reports a line that ends the open block of one of verbatimTags. To Claude Code only its own end tag
// does.
func (b *markdownBlocks) closesVerbatim(text []byte) bool {
	if b.asClaude {
		return bytes.Contains(bytes.ToLower(text), b.html.closing)
	}
	return closesVerbatimHTML(text)
}

// closesVerbatimHTML reports a line that holds the end tag of any of verbatimTags, which need not be the one that
// opened the block.
func closesVerbatimHTML(text []byte) bool {
	for {
		at := bytes.Index(text, []byte("</"))
		if at < 0 {
			return false
		}
		text = text[at+2:]
		if tag := verbatimTagAt(text); tag > 0 && tag < len(text) && text[tag] == '>' {
			return true
		}
	}
}

// verbatimTagAt returns the length of the name in verbatimTags that text starts with, in any case, or 0.
func verbatimTagAt(text []byte) int {
	for _, tag := range verbatimTags {
		if len(text) >= len(tag) && bytes.EqualFold(text[:len(tag)], tag) {
			return len(tag)
		}
	}
	return 0
}

var commentOpening, commentClosing = []byte("<!--"), []byte("-->")

// commentLength returns the length of the HTML comment text starts with, or -1 when it does not end in text. <!--> and
// <!---> are whole comments.
func commentLength(text []byte) int {
	body := text[len(commentOpening):]
	switch {
	case bytes.HasPrefix(body, commentClosing[2:]):
		return len(commentOpening) + 1
	case bytes.HasPrefix(body, commentClosing[1:]):
		return len(commentOpening) + 2
	}
	end := bytes.Index(body, commentClosing)
	if end < 0 {
		return -1
	}
	return len(commentOpening) + end + len(commentClosing)
}
