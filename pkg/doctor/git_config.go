package doctor

import "strings"

// gitConfigReader reads text from start to end, and never goes back, so a file of any shape costs its length (review
// round 2, R2-M1).
type gitConfigReader struct {
	text string
	// at is the next byte to read, and section the section it is in.
	at      int
	section string
	// wanted and wantedKey are the section and the key whose values it keeps.
	wanted, wantedKey string
	values            []string
}

// gitConfigValues returns the values of key in the sections named section, both in lower case, of text, which it reads
// as git reads a config file: a section line such as [submodule "name"], or the older [submodule.name], with a key
// allowed after it on the same line, then "key = value" lines, with # and ; starting a comment. A key with no = has no
// value. It calls charge with the bytes it reads, and stops when charge returns false.
func gitConfigValues(text, section, key string, charge func(int) bool) []string {
	reader := gitConfigReader{text: text, wanted: section, wantedKey: key}
	for start := 0; start < len(text) && reader.next() && charge(reader.at-start); {
		start = reader.at
	}
	return reader.values
}

// next reads a space, a comment, a section or a key with its value, and reports true.
func (r *gitConfigReader) next() bool {
	switch c := r.text[r.at]; {
	case isGitConfigSpace(c):
		r.at++
	case c == '#' || c == ';':
		r.skipTo("\n")
	case c == '[':
		r.readSection()
	default:
		r.readKey()
	}
	return true
}

// isGitConfigSpace reports a byte git skips before a key, a line end included.
func isGitConfigSpace(c byte) bool {
	return isSpaceOrTab(c) || c == '\n' || c == '\r'
}

// skipTo goes on at the first of ends, or at the end of the text, and returns the text it stepped over.
func (r *gitConfigReader) skipTo(ends string) string {
	rest := r.text[r.at:]
	length := strings.IndexAny(rest, ends)
	if length < 0 {
		length = len(rest)
	}
	r.at += length
	return rest[:length]
}

func (r *gitConfigReader) readKey() {
	key := strings.TrimSpace(r.skipTo("=\n"))
	if r.at == len(r.text) || r.text[r.at] == '\n' {
		return
	}
	value, after := gitConfigValue(r.text[r.at+1:])
	r.at = len(r.text) - len(after)
	if r.section == r.wanted && strings.EqualFold(key, r.wantedKey) {
		r.values = append(r.values, value)
	}
}

// readSection reads the name of a section, without the name of its own that follows it. A section that does not close on
// its line has no name.
func (r *gitConfigReader) readSection() {
	length := gitConfigSectionLength(r.text[r.at:])
	if length == 0 {
		r.section = ""
		r.skipTo("\n")
		return
	}
	name := r.text[r.at+1 : r.at+length-1]
	if end := strings.IndexAny(name, gitConfigNameEnds); end >= 0 {
		name = name[:end]
	}
	r.section = strings.ToLower(name)
	r.at += length
}

// gitConfigNameEnds are the bytes that end a section's name.
const gitConfigNameEnds = ". \t\""

// gitConfigSectionLength returns the length of the section text starts with, its ] included, or 0 when it does not close
// on its line. A ] in quotes is part of a name.
func gitConfigSectionLength(text string) int {
	quoted := false
	for at := 0; at < len(text) && text[at] != '\n'; at++ {
		switch c := text[at]; {
		case c == '\\' && quoted && !strings.HasPrefix(text[at+1:], "\n"):
			at++
		case c == '"':
			quoted = !quoted
		case c == ']' && !quoted:
			return at + 1
		}
	}
	return 0
}
