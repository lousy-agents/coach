package doctor

// findReferences returns the references in text, a file's content with its BOM dropped: those of its frontmatter values
// that read as a path, then every inline Markdown link outside code and comments, each group in text order. It returns
// at most limit and one more, which tells the caller that there are more. It calls tick as it scans, and returns what it
// has when tick returns false.
func findReferences(text []byte, front frontmatter, limit int, tick func() bool) []reference {
	meter := workMeter{tick: tick}
	found := valueReferences(text, front.references, meter.charge)
	charge := func(n int) bool { return meter.charge(n) && len(found) <= limit }
	place := newLineCursor(text)
	if !mayHoldLink(text) {
		charge(len(text))
		return found
	}
	blocks := markdownBlocks{text: text, body: front.links, prose: func(lines []proseLines, _ proseKind) {
		if !mayHoldLink(text[lines[0].start:lines[len(lines)-1].end]) {
			return
		}
		prose := newMarkdownProse(text, lines, "\n")
		links := findMarkdownLinks(prose.text, charge)
		quotes := linkQuotes(prose.text, links)
		for i, link := range links {
			start := prose.inFile(link.targetStart)
			found = append(found, reference{
				target: string(prose.text[link.targetStart:link.targetEnd]), evidence: quotes[i],
				at: place.rangeOf(start, start+link.targetEnd-link.targetStart),
			})
		}
	}}
	blocks.scan(charge)
	if len(found)-1 > limit {
		found = found[:limit+1]
	}
	return found
}

// valueWork is how many bytes a frontmatter value counts as on top of its own, since looking at each takes many times as
// long as reading past a letter.
const valueWork = 32

func valueReferences(text []byte, values []frontmatterString, charge func(int) bool) []reference {
	found := make([]reference, 0, len(values))
	place := newLineCursor(text)
	for _, value := range values {
		if !charge(value.end - value.offset + valueWork) {
			break
		}
		if readsAsPath(value.text) {
			found = append(found, reference{
				target: string(value.text), evidence: string(value.text[:quotedLength(len(value.text))]), at: place.rangeOf(value.offset, value.end), inFrontmatter: true,
			})
		}
	}
	return found
}

// linkQuotes returns what a finding can quote of each of links, which are in text. Images inside one another quote the
// same text again and again, so quotes longer in all than text share one copy of it (review round 2, R2-L7).
func linkQuotes(text []byte, links []markdownLink) []string {
	total := 0
	for _, link := range links {
		total += quotedLength(link.end - link.start)
	}
	copied := func(start, end int) string { return string(text[start:end]) }
	if total > len(text) {
		whole := string(text)
		copied = func(start, end int) string { return whole[start:end] }
	}
	quotes := make([]string, len(links))
	for i, link := range links {
		quotes[i] = copied(link.start, link.start+quotedLength(link.end-link.start))
	}
	return quotes
}

// quotedLength is how much a finding can quote of a text of length bytes: as much as cutRepositoryText reads.
func quotedLength(length int) int { return min(length, maxRepositoryTextBytes+1) }
