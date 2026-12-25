package doctor

// quotedKeepBytes is how many decoded bytes of a quoted string the parser keeps: enough to resolve one that names a
// file and to know that a longer one names none, which is also enough for the report's cut copy.
const quotedKeepBytes = maxImportTargetBytes + 1

// parseQuoted reads a single- or double-quoted string that starts at start and closes on its own line, and returns
// where it ends. One left open at the end of the line spans lines, which the dialect does not read. Where tick ends
// the scan, the string ends there, at the end of the line.
func parseQuoted(text []byte, start, end int, tick func() bool) (frontmatterString, int, frontmatterProblem) {
	if text[start] == '\'' {
		return parseSingleQuoted(text, start, end, tick)
	}
	return parseDoubleQuoted(text, start, end, tick)
}

// keptBytes gathers a quoted string's decoded bytes, keeping the first quotedKeepBytes, one more than a copy keeps, so
// the copy knows it was cut.
type keptBytes struct {
	bytes []byte
}

func (k *keptBytes) add(c byte) {
	if len(k.bytes) < quotedKeepBytes {
		k.bytes = append(k.bytes, c)
	}
}

func (k *keptBytes) addString(s string) {
	for i := 0; i < len(s); i++ {
		k.add(s[i])
	}
}

func (k *keptBytes) value(offset, end int) frontmatterString {
	return frontmatterString{text: k.bytes, offset: offset, end: end}
}
