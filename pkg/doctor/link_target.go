package doctor

// maxTargetParentheses is how deep the parentheses in a link's target may nest, the bound CommonMark's reference
// implementation has, so text such as "](" repeated costs a fixed number of reads of each byte.
const maxTargetParentheses = 32

// target reads the target, which may be empty.
func (t *linkTail) target() bool {
	if t.take('<') {
		return t.bracketedTarget()
	}
	t.targetStart = t.at
	depth := 0
	for t.at < len(t.text) {
		c := t.text[t.at]
		if c <= ' ' || c == 0x7F || (c == ')' && depth == 0) {
			break
		}
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth > maxTargetParentheses || !t.targetByte() || !t.count() {
			return false
		}
	}
	t.targetEnd = t.at
	return depth == 0
}

// bracketedTarget reads a target in angle brackets, which may hold spaces but no line end.
func (t *linkTail) bracketedTarget() bool {
	t.targetStart = t.at
	for t.at < len(t.text) {
		switch t.text[t.at] {
		case '>':
			t.targetEnd = t.at
			t.at++
			return true
		case '<', '\n':
			return false
		}
		if !t.targetByte() || !t.count() {
			return false
		}
	}
	return false
}

// targetByte steps over one byte of a target, an escape or a run of backticks, and reports false at a code span: a
// target in one is an example.
func (t *linkTail) targetByte() bool {
	if t.text[t.at] != '`' {
		t.at += escapedLength(t.text, t.at)
		return true
	}
	end, isCode := t.spans.endOf(t.at)
	if isCode {
		return false
	}
	t.at = end
	return true
}
