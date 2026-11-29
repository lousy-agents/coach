package render

import (
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
)

// causeGroup is one instruction on the first screen: every diagnostic that carries the same message, whatever its code.
type causeGroup struct {
	codes   []string
	message string
	count   int
}

// repeats is the count to print: the diagnostics of the group, but only when some code reported the cause more than once,
// since one report from each of two phases is one cause, not two occurrences. A count of one prints nothing.
func (g causeGroup) repeats() int {
	if g.count > len(g.codes) {
		return g.count
	}
	return 1
}

// groupCauses merges diagnostics that say the same thing, because two analysis phases that fail on one cause (a go.mod
// that needs a newer Go fails the call graph and the layer-bypass load alike) each report it under their own code, and
// the reader needs the instruction once. A message is compared without the raw error the tool captured.
func groupCauses(diagnostics []domain.Diagnostic) []causeGroup {
	indexByMessage := make(map[string]int, len(diagnostics))
	var groups []causeGroup
	for _, diagnostic := range diagnostics {
		message := withoutRawError(diagnostic.Message)
		i, seen := indexByMessage[message]
		if !seen {
			i = len(groups)
			indexByMessage[message] = i
			groups = append(groups, causeGroup{message: message})
		}
		groups[i].count++
		if !slices.Contains(groups[i].codes, diagnostic.Code) {
			groups[i].codes = append(groups[i].codes, diagnostic.Code)
		}
	}
	return groups
}

const rawErrorMarker = " (err: "

// withoutRawError drops a trailing " (err: ...)" that a message ends with, the error text of the failed tool, which
// the JSON report keeps whole. A parenthesis that closes before the message's end is part of the message.
func withoutRawError(message string) string {
	cut := strings.LastIndex(message, rawErrorMarker)
	if cut < 0 || !closesAtEnd(message[cut+1:]) {
		return message
	}
	return message[:cut]
}

// closesAtEnd reports whether the parenthesis that opens the text closes at its last character and nowhere earlier.
func closesAtEnd(text string) bool {
	depth := 0
	for i, r := range text {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i == len(text)-1
			}
		}
	}
	return false
}
