package noshow

import (
	"bytes"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow/internal/claudefront"
)

const dashLine = "---"

// lostPaths finds the paths of a rule that Claude Code read none from, where they are written at the margin and name some
// files: below a --- that ends what it takes for the frontmatter early, or where no line of dashes closes it. block is what
// Claude Code takes for the frontmatter, when found is set. A line of dashes at the margin is one that every reader takes for
// the end.
func lostPaths(text []byte, block claudefront.Block, found bool, tick func() bool) keyProblem {
	if !bytes.HasPrefix(text, []byte(dashLine)) || !bytes.Contains(text, []byte("\n"+rulePathsKey+":")) {
		return keyProblem{}
	}
	first, rest := cutTextLine(text, 0)
	if !isDashLine(first) || found && isDashLine(lineAround(text, block.End)) {
		return keyProblem{}
	}
	from, status := rest, keyNeverClosed
	end := findLine(text, rest, isDashLine, tick)
	if end >= 0 {
		_, from = cutTextLine(text, block.End)
		status = keyCutEarly
	} else if found && isDashLine(bytes.TrimSpace(lineAround(text, block.End))) {
		return keyProblem{}
	} else if end = findLine(text, rest, isBlankLine, tick); end < 0 {
		end = len(text)
	}
	at := findLine(text[:end], from, startsPaths, tick)
	if at < 0 || !limitsFiles(text[at:end]) {
		return keyProblem{}
	}
	return keyPlace{start: at, end: at + len(lineText(text[at:]))}.problem(text, rulePathsKey, status)
}

// noteLost makes lost, the paths that the reader did not find, the problem of the rule. A key that it found and reads nothing
// from comes first, unless no line closes the frontmatter, which then is the cause of that too.
func (r *keyReading) noteLost(lost keyProblem) {
	isUnread := r.problem.status != "" && r.problem.status != keyWrongName && r.problem.status != keyOtherTool
	if lost.status == keyNeverClosed || lost.status != "" && !isUnread {
		r.problem = lost
	}
}

// cutTextLine returns the line of text that starts at from, and where the next one starts.
func cutTextLine(text []byte, from int) (line []byte, next int) {
	if length := bytes.IndexByte(text[from:], '\n'); length >= 0 {
		return text[from : from+length], from + length + 1
	}
	return text[from:], len(text)
}

// lineAround returns the line of text that holds at.
func lineAround(text []byte, at int) []byte {
	line, _ := cutTextLine(text, bytes.LastIndexByte(text[:at], '\n')+1)
	return line
}

// findLine returns where the first line at or after from that is starts, or -1.
func findLine(text []byte, from int, is func(line []byte) bool, tick func() bool) int {
	for from < len(text) && tick() {
		line, next := cutTextLine(text, from)
		if is(line) {
			return from
		}
		from = next
	}
	return -1
}

func isDashLine(line []byte) bool  { return string(bytes.TrimRight(line, " \t\r")) == dashLine }
func isBlankLine(line []byte) bool { return len(bytes.TrimSpace(line)) == 0 }

// startsPaths reports a line that starts with the key paths, at the margin.
func startsPaths(line []byte) bool {
	after, found := bytes.CutPrefix(line, []byte(rulePathsKey+":"))
	return found && (len(after) == 0 || isSpaceOrTab(after[0]) || after[0] == '\r')
}

// limitsFiles reports whether the paths that text starts with, which nobody parses, name some files and not all: they have a
// list below them, or a value on their line that is more than patterns for every file.
func limitsFiles(text []byte) bool {
	line, next := cutTextLine(text, 0)
	value, _, _ := strings.Cut(strings.TrimSpace(string(line[len(rulePathsKey)+1:])), " #")
	if value = strings.Trim(value, " []"); value == "" || value[0] == '#' {
		return next < len(text) && (isSpaceOrTab(text[next]) || text[next] == '-')
	}
	return limitsRuleTo(strings.Split(strings.NewReplacer(`"`, "", "'", "").Replace(value), ","))
}
