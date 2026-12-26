package doctor

import "github.com/lousy-agents/coach/pkg/doctor/internal/vscodefront"

const applyToKey = "applyTo"

// copilotReading is what VS Code reads from a Copilot instruction file: its applyTo, the values of its reference keys, and
// where the text below its frontmatter starts, 0 when it has none.
type copilotReading struct {
	applyTo    keyReading
	references []frontmatterString
	body       int
}

func readCopilotFrontmatter(text []byte, tick func() bool) copilotReading {
	header, found := vscodefront.Find(text, tick)
	if !found {
		return copilotReading{}
	}
	read := copilotReading{body: header.Body}
	names := append([]string{applyToKey}, referenceKeys...)
	body := text[header.Start:header.End]
	if !mayGiveKey(body, names) {
		return read
	}
	entries, err := vscodefront.Read(body, vscodefront.Keys{WithItems: referenceKeys, WithoutItems: []string{applyToKey}}, tick)
	if err != nil {
		read.applyTo = tooDeepReading(keyFinder{text: text, start: header.Start, end: header.End, tick: tick}, names)
		return read
	}
	applyTo := vscodefront.Entry{}
	hasApplyTo := false
	for _, entry := range entries {
		if string(entry.Key.Text) == applyToKey {
			applyTo, hasApplyTo = entry, true
		} else {
			read.references = append(read.references, entryStrings(entry, header.Start)...)
		}
	}
	read.applyTo = applyToReading(text, header, applyTo, hasApplyTo, tick)
	return read
}

// tooDeepReading says that a header nests too deep to read, when it writes one of the keys names.
func tooDeepReading(keys keyFinder, names []string) keyReading {
	return keyReading{undecided: ReasonTooDeep, at: keys.positionOfFirst(names)}
}

// entryStrings returns the text of entry, or that of each of its items, placed in the text that the header starts at start
// of.
func entryStrings(entry vscodefront.Entry, start int) []frontmatterString {
	values := entry.Items
	if entry.Kind == vscodefront.Text {
		values = []vscodefront.Scalar{entry.Text}
	}
	found := make([]frontmatterString, 0, len(values))
	for _, value := range values {
		found = append(found, frontmatterString{text: value.Text, offset: start + value.Start, end: start + value.End})
	}
	return found
}
