package doctor

// parseFlowList reads a flow list of strings, [a, "b"], that closes on the line it opens, and passes each item to
// emit, stopping early when emit returns false. A trailing comma is allowed, as YAML allows it.
func parseFlowList(text []byte, open, end int, tick func() bool, emit func(frontmatterString) bool) frontmatterProblem {
	expectItem := true
	for i := open + 1; ; {
		i = skipSpacesAndTabs(text, i, end)
		if i == end || text[i] == '#' {
			return frontmatterProblem{offset: open, reason: ReasonMultilineValue}
		}
		switch c := text[i]; {
		case c == ']':
			return checkValueEnd(text, i+1, end)
		case c == ',' && !expectItem:
			expectItem = true
			i++
			continue
		case !expectItem || c == ',':
			return frontmatterProblem{offset: i, reason: ReasonInvalidScalar}
		}
		value, after, problem := parseFlowItem(text, i, end, tick)
		if problem.found() {
			return problem
		}
		if !emit(value) {
			return frontmatterProblem{}
		}
		expectItem = false
		i = after
	}
}
