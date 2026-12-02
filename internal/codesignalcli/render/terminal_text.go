package render

import (
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
)

// terminalText is text that a repository can control, made safe to write to a terminal. The readiness
// text prints what a package.json declares, what is installed, what a policy names and the name of any
// uncommitted file, and a terminal acts on control characters in it: an OSC sequence retitles the window
// or writes the clipboard, a CSI sequence clears or rewrites the screen. Text that shellword.Printable
// accepts is returned as it is; anything else is shown in Go syntax, so each such character is visible as
// an escape ("\x1b", "\a", "\u009b") and none reaches the terminal. The JSON output needs no such step,
// because encoding/json escapes control characters itself.
func terminalText(text string) string {
	return shellword.Display(text)
}

// terminalList is items joined by sep, each made safe on its own, so a hostile item cannot hide the
// separator between two others.
func terminalList(items []string, sep string) string {
	safe := make([]string, len(items))
	for i, item := range items {
		safe[i] = terminalText(item)
	}
	return strings.Join(safe, sep)
}

// terminalLines is free text made safe line by line. A newline stays a line break, the layout a multi-line message is
// printed in; every other control character is escaped, as terminalText escapes it.
func terminalLines(text, sep string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = terminalText(line)
	}
	return strings.Join(lines, sep)
}

// detailBlock lays a multi-line detail out for a readiness line: a "detail:" header, then each line on its own line,
// indented, and each line through terminalText, so every control character other than the newline stays escaped. A detail
// with no newline gets no block and keeps its single-line form.
func detailBlock(indent, detail string) string {
	if !strings.Contains(detail, "\n") {
		return ""
	}
	var b strings.Builder
	b.WriteString(indent + "detail:\n")
	for _, line := range strings.Split(detail, "\n") {
		b.WriteString(indent + "  " + terminalText(line) + "\n")
	}
	return b.String()
}

// inlineDetail is a single-line detail as a readiness line shows it, or "" for a detail that spans lines, which detailBlock lays out.
func inlineDetail(detail string) string {
	if strings.Contains(detail, "\n") {
		return ""
	}
	return terminalText(detail)
}
