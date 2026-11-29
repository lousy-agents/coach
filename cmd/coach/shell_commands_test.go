package main

import "strings"

// shellCommands splits one line of a shell script into its simple commands, each as its words with the quotes taken off
// and their contents kept as written (a backslash inside single quotes is a backslash). A command ends at an unquoted
// pipe, parenthesis, semicolon or ampersand. Inside double quotes a $( opens commands of their own, with quotes of their
// own, up to its closing parenthesis; they come out of the line among the others, in order of their end. The second result
// is true when a quote is still open at the end of the line, which holds for a $( inside it as well. It reads the scripts this repository ships, not every
// shell.
func shellCommands(line string) ([][]string, bool) {
	reader := &shellReader{runes: []rune(line)}
	reader.readCommands(false)
	return reader.commands, reader.open
}

type shellReader struct {
	runes    []rune
	pos      int
	commands [][]string
	open     bool
}

func isShellSeparator(r rune) bool { return strings.ContainsRune("|();&", r) }

func isShellBlank(r rune) bool { return r == ' ' || r == '\t' }

// readCommands reads commands up to the end of the line or, in a command substitution, up to its closing parenthesis.
func (r *shellReader) readCommands(substitution bool) {
	var words []string
	depth := 0
	flush := func() {
		if len(words) > 0 {
			r.commands = append(r.commands, words)
			words = nil
		}
	}
	for r.pos < len(r.runes) {
		c := r.runes[r.pos]
		if substitution && c == ')' && depth == 0 {
			r.pos++
			flush()
			return
		}
		switch {
		case isShellBlank(c):
			r.pos++
		case isShellSeparator(c):
			depth += parenthesisDepth(c)
			r.pos++
			flush()
		default:
			words = append(words, r.readWord())
		}
	}
	flush()
}

func parenthesisDepth(c rune) int {
	switch c {
	case '(':
		return 1
	case ')':
		return -1
	}
	return 0
}
