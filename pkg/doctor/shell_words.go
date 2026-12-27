package doctor

import "strings"

// shellWords splits command into its words as a shell does, without the quotes and backslashes around them. It takes
// nothing else into account: a variable stays as it is written, in one word with what is in its braces.
func shellWords(command string, tick func() bool) []string {
	reader := shellReader{command: command}
	for reads := 0; reader.at < len(command); reads++ {
		if reads%256 == 0 && !tick() {
			return nil
		}
		reader.read()
		reader.at++
	}
	reader.endWord()
	return reader.words
}

// shellReader is how far a command is read: quote is the kind of quote that is open, and braces how many of a variable's are.
type shellReader struct {
	command string
	at      int
	words   []string
	word    strings.Builder
	quote   byte
	braces  int
}

func (r *shellReader) read() {
	c := r.command[r.at]
	switch {
	case c == '\\' && r.quote != '\'' && r.at+1 < len(r.command):
		r.at++
		r.word.WriteByte(r.command[r.at])
	case r.quote != 0 && c == r.quote:
		r.quote = 0
	case r.quote != 0:
		r.word.WriteByte(c)
	case c == '\'' || c == '"':
		r.quote = c
	case r.braces == 0 && strings.IndexByte(shellMarks, c) >= 0:
		r.endWord()
	default:
		r.countBrace(c)
		r.word.WriteByte(c)
	}
}

func (r *shellReader) countBrace(c byte) {
	switch {
	case c == '{' && strings.HasSuffix(r.command[:r.at], "$"):
		r.braces++
	case c == '}' && r.braces > 0:
		r.braces--
	}
}

func (r *shellReader) endWord() {
	if r.word.Len() > 0 {
		r.words = append(r.words, r.word.String())
		r.word.Reset()
	}
}
