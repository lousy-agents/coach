package noshow

// takeQuoteMark takes a block quote's mark, a > after at most three spaces with one space after it, and reports whether
// there is one. To Claude Code a tab after the > is a part of the mark too, and the columns count from what follows it.
func (l *markdownLine) takeQuoteMark() bool {
	if l.indent() >= tabStop || l.isBlank() || l.text[l.ink] != '>' {
		return false
	}
	l.takeMarker(1)
	if !l.asClaude || l.wideTabs {
		l.takeIndent(1)
		return true
	}
	if l.at < l.ink {
		l.at++
	}
	l.column = 0
	l.findInk()
	return true
}
