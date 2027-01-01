package claudefront

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow/internal/jstext"
)

// listBrackets is where the brackets of a list stand in a text that Claude Code put quotes around, as YAML refuses the list.
// The first opens the text. last is where the one that closes it stands, or -1 when none does.
type listBrackets struct {
	found bool
	last  int
	// joinsClass says that the first item starts with a class, as in [[Rr]eadme.md, a.md]. The bracket before it only adds a
	// character to the class, so that item still matches.
	joinsClass bool
}

// openIn reports whether the part from start on holds the bracket that opens the list, and no class that it joins.
func (b listBrackets) openIn(start int) bool { return b.found && start == 0 && !b.joinsClass }

// closeIn reports whether the bracket that closes the list stands from start to end.
func (b listBrackets) closeIn(start, end int) bool {
	return b.found && start <= b.last && b.last < end
}

// findListBrackets tells a list from a pattern that starts with a class, such as [Rr]eadme.md: the bracket that opens a list
// closes at the end of the text, but for a comment, or nowhere.
func findListBrackets(text string) listBrackets {
	if !strings.HasPrefix(text, "[") {
		return listBrackets{}
	}
	brackets := listBrackets{last: closingBracket(text), joinsClass: strings.HasPrefix(trimmed(text[1:]), "[")}
	if brackets.last < 0 {
		brackets.found = strings.IndexByte(text, ']') < 0
	} else {
		brackets.found = endsText(text[brackets.last+1:])
	}
	return brackets
}

// closingBracket returns where the bracket that opens text is closed, or -1.
func closingBracket(text string) int {
	open := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '[':
			open++
		case ']':
			if open--; open == 0 {
				return i
			}
		}
	}
	return -1
}

// endsText reports whether nothing but white space or a comment is left in rest.
func endsText(rest string) bool {
	after := strings.TrimLeftFunc(rest, jstext.IsSpace)
	return after == "" || after[0] == '#' && len(after) < len(rest)
}
