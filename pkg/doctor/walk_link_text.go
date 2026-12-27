package doctor

// readLinkText returns a link's text, reading it from the FS only the first time. Empty text is invalid. A link that is
// not there when it is read was deleted during the run, so nothing says where it led.
func (w *walker) readLinkText(real string) (string, NoticeReason, bool) {
	if text, found := w.linkTexts[real]; found {
		return text, "", true
	}
	if w.links == nil {
		return "", ReasonNoLinkFacts, true
	}
	var text string
	var err error
	if !w.fsCall(func() { text, err = w.links.ReadLink(real) }) {
		return "", "", false
	}
	switch reason := fileErrorReason(err); {
	case err != nil && reason == ReasonNotExist:
		return "", ReasonOther, true
	case err != nil:
		return "", reason, true
	case text == "":
		return "", ReasonInvalid, true
	}
	w.linkTexts[real] = text
	return text, "", true
}
