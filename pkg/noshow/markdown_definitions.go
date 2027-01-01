package noshow

// takeDefinitions adds the labels of the link definitions a paragraph's text starts with, and returns where the rest of
// it starts.
func (l linkLabels) takeDefinitions(text []byte, charge func(int) bool) int {
	at := 0
	for at < len(text) {
		label := linkLabelLength(text[at:])
		if label == 0 || at+label >= len(text) || text[at+label] != ':' {
			break
		}
		end, _ := readDefinition(text, at+label+1)
		if end < 0 || !charge(end-at) {
			break
		}
		l[labelKey(text[at+1:at+label-1])] = true
		at = end
	}
	return at
}
