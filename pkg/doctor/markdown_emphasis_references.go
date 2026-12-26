package doctor

import "bytes"

// withoutReferences returns text with each [label] and [text][label] that names one of labels, as the label is written
// there, blanked: Claude Code looks past those before it looks for the other stretches. A bracket that starts none is
// charged the longest label, since as much may have been read for it, and again for the next bracket in that label.
func withoutReferences(text []byte, labels linkLabels, charge func(int) bool) []byte {
	if len(labels) == 0 {
		return text
	}
	blanked := bytes.Clone(text)
	for at := 0; at < len(text); {
		length := referenceLength(text[at:], labels)
		read := max(length, 1)
		if length == 0 && text[at] == '[' {
			read = min(len(text)-at, maxLinkLabelBytes)
		}
		if !charge(read) {
			break
		}
		for i := range length {
			blanked[at+i] = ' '
		}
		at += max(length, 1)
	}
	return blanked
}

// referenceLength returns the length of the reference text starts with, or 0. [label][] and [label]( are none here.
func referenceLength(text []byte, labels linkLabels) int {
	length := linkLabelLength(text)
	if length == 0 || bytes.HasPrefix(text[length:], []byte("[]")) || bytes.HasPrefix(text[length:], []byte("(")) {
		return 0
	}
	label := text[1 : length-1]
	if next := linkLabelLength(text[length:]); next > 0 {
		label, length = text[length+1:length+next-1], length+next
	}
	if !labels[string(label)] {
		return 0
	}
	return length
}
