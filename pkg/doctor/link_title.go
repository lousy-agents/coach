package doctor

// title reads a title in quotes or parentheses and the space after it, when one is there.
func (t *linkTail) title() bool {
	if !t.startsTitle() {
		return true
	}
	return t.quotedTitle() && t.space()
}

func (t *linkTail) startsTitle() bool {
	if t.at >= len(t.text) {
		return false
	}
	switch t.text[t.at] {
	case '"', '\'', '(':
		return true
	}
	return false
}

// titleClosing returns the mark that ends a title that starts with opening.
func titleClosing(opening byte) byte {
	if opening == '(' {
		return ')'
	}
	return opening
}

// quotedTitle reads the title that starts at at, up to just past its closing mark.
func (t *linkTail) quotedTitle() bool {
	t.at++
	return t.endTitle(titleClosing(t.text[t.at-1]))
}

// endTitle reads the rest of an open title, up to just past closing. When closing is missing it reads all of the text.
func (t *linkTail) endTitle(closing byte) bool {
	for ; t.at < len(t.text); t.at += escapedLength(t.text, t.at) {
		switch t.text[t.at] {
		case closing:
			t.at++
			return true
		case '(':
			if closing == ')' {
				return false
			}
		}
		if !t.count() {
			return false
		}
	}
	return false
}
