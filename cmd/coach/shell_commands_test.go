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

func (r *shellReader) readWord() string {
	var word strings.Builder
	for r.pos < len(r.runes) {
		c := r.runes[r.pos]
		if isShellBlank(c) || isShellSeparator(c) {
			break
		}
		r.pos++
		switch c {
		case '\'':
			r.readSingleQuoted(&word)
		case '"':
			r.readDoubleQuoted(&word)
		default:
			word.WriteRune(c)
		}
	}
	return word.String()
}

func (r *shellReader) readSingleQuoted(word *strings.Builder) {
	for r.pos < len(r.runes) {
		c := r.runes[r.pos]
		r.pos++
		if c == '\'' {
			return
		}
		word.WriteRune(c)
	}
	r.open = true
}

func (r *shellReader) readDoubleQuoted(word *strings.Builder) {
	for r.pos < len(r.runes) {
		c := r.runes[r.pos]
		r.pos++
		switch {
		case c == '"':
			return
		case c == '$' && r.pos < len(r.runes) && r.runes[r.pos] == '(':
			r.pos++
			word.WriteRune(c)
			r.readCommands(true)
		default:
			word.WriteRune(c)
		}
	}
	r.open = true
}
