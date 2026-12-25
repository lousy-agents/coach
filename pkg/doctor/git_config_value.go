package doctor

import "strings"

// gitConfigValue returns the value text starts with, just past its =, as git's config reads one, and what comes after
// its line. Spaces before it are skipped, those that start a line it goes on in included. Quotes are dropped, a
// backslash starts an escape or, at the end of a line, joins the next one, and outside quotes a # or ; starts a comment
// and spaces at either end are dropped.
func gitConfigValue(text string) (value, after string) {
	read := []byte{}
	// kept is how much of read is known to be part of the value: what follows is spaces that may end it.
	kept, quoted := 0, false
	for at := 0; at < len(text); at++ {
		c := text[at]
		switch {
		case c == '\n':
			return string(read[:kept]), text[at+1:]
		case c == '"':
			quoted = !quoted
			kept = len(read)
			continue
		case !quoted && (c == '#' || c == ';'):
			_, after, _ = strings.Cut(text[at:], "\n")
			return string(read[:kept]), after
		case c == '\\':
			escaped, length := gitConfigEscape(text[at+1:])
			read = append(read, escaped...)
			kept = len(read)
			at += length
			continue
		}
		isSpace := isSpaceOrTab(c) || c == '\r'
		if isSpace && !quoted && len(read) == 0 {
			continue
		}
		read = append(read, c)
		if !isSpace {
			kept = len(read)
		}
	}
	return string(read[:kept]), ""
}

// gitConfigEscape returns what the escape whose backslash text follows stands for, and how many bytes of text it takes.
// A backslash before a line end stands for nothing.
func gitConfigEscape(text string) (string, int) {
	switch {
	case strings.HasPrefix(text, "\r\n"):
		return "", 2
	case text == "", text[0] == '\n':
		return "", min(len(text), 1)
	case text[0] == 't':
		return "\t", 1
	}
	return text[:1], 1
}
