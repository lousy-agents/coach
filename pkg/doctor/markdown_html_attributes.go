package doctor

import "bytes"

// attributes reads every attribute, each after a space, and the space after the last, and reports false at an = with no
// value after it.
func (t *htmlTag) attributes() bool {
	for t.space() && t.attributeName() {
		afterName := t.at
		t.space()
		if !t.take('=') {
			t.at = afterName
			continue
		}
		t.space()
		if !t.attributeValue() {
			return false
		}
	}
	return true
}

func (t *htmlTag) attributeName() bool {
	start := t.at
	for t.at < len(t.text) && isAttributeNameByte(t.text[t.at], t.at == start) {
		t.at++
	}
	return t.at > start
}

func isAttributeNameByte(c byte, first bool) bool {
	return isASCIILetter(c) || c == '_' || c == ':' || !first && (isDigit(c) || c == '.' || c == '-')
}

func (t *htmlTag) attributeValue() bool {
	if t.at < len(t.text) && (t.text[t.at] == '"' || t.text[t.at] == '\'') {
		length := bytes.IndexByte(t.text[t.at+1:], t.text[t.at])
		t.at += length + 2
		return length >= 0
	}
	start := t.at
	for t.at < len(t.text) && !isTagSpace(t.text[t.at]) && bytes.IndexByte([]byte("\"'=<>`"), t.text[t.at]) < 0 {
		t.at++
	}
	return t.at > start
}
