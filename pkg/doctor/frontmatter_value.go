package doctor

// parseInlineValue reads the value in text[start:end], which starts with no space and runs to the end of its line: a
// quoted or plain string, or, outside a list, a flow list of strings. It passes each string to emit, and stops early
// when emit returns false. It reports null for a plain null such as ~, and a problem for anything else
// (docs/doctor/spec.md, "Frontmatter"). It calls tick as it scans a long value (scanTicker); once tick returns false,
// what it reads of the value no longer matters, since the parser then sees the run has ended and keeps nothing.
func parseInlineValue(text []byte, start, end int, inList bool, tick func() bool, emit func(frontmatterString) bool) (bool, frontmatterProblem) {
	switch c := text[start]; {
	case c == '[' && !inList:
		return false, parseFlowList(text, start, end, tick, emit)
	case c == '"' || c == '\'':
		value, after, problem := parseQuoted(text, start, end, tick)
		if problem.found() {
			return false, problem
		}
		if problem = checkValueEnd(text, after, end); !problem.found() {
			emit(value)
		}
		return false, problem
	}
	if reason, bad := valueStartProblem(text, start, end); bad {
		return false, frontmatterProblem{offset: start, reason: reason}
	}
	return parsePlainValue(text, start, end, tick, emit)
}

// scanTicker counts the work of a scan over a value, one step each time it passes another bytesPerTick bytes, so a
// value as long as the file never keeps the run from its context (review round 2, R2-M1).
type scanTicker struct {
	tick func() bool
	next int
}

func newScanTicker(start int, tick func() bool) scanTicker {
	return scanTicker{tick: tick, next: start + bytesPerTick}
}

// at counts the scan's work up to offset i, which may step over several bytes at once, and reports whether the scan
// may go on.
func (s *scanTicker) at(i int) bool {
	if i < s.next {
		return true
	}
	s.next = i + bytesPerTick
	return s.tick()
}

// valueStartProblem reports a value whose first character makes it something other than a string the dialect reads.
func valueStartProblem(text []byte, start, end int) (NoticeReason, bool) {
	c := text[start]
	followedByBlank := start+1 == end || isSpaceOrTab(text[start+1])
	switch {
	case c == '[' || c == '{':
		return ReasonNotAString, true
	case (c == '-' || c == '?' || c == ':') && followedByBlank:
		return ReasonNotAString, true
	case c == '|' || c == '>':
		return ReasonMultilineValue, true
	case c == '@' || c == '`' || c == '%' || c == ',' || c == ']' || c == '}':
		return ReasonInvalidScalar, true
	}
	return propertyProblem(c)
}

// propertyProblem reports an anchor, an alias or a tag, which the dialect does not support.
func propertyProblem(c byte) (NoticeReason, bool) {
	switch c {
	case '&':
		return ReasonAnchor, true
	case '*':
		return ReasonAlias, true
	case '!':
		return ReasonTag, true
	}
	return "", false
}

// checkValueEnd checks that only spaces and tabs, then perhaps a comment after at least one of them, follow a quoted
// value or a flow list that ended at after.
func checkValueEnd(text []byte, after, end int) frontmatterProblem {
	rest := skipSpacesAndTabs(text, after, end)
	if rest == end || (rest > after && text[rest] == '#') {
		return frontmatterProblem{}
	}
	return frontmatterProblem{offset: rest, reason: ReasonInvalidScalar}
}
