package main

import "strings"

// readWord reads one word, with its quotes taken off: single quotes keep everything, double quotes keep everything but a
// $( that opens commands of its own.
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
