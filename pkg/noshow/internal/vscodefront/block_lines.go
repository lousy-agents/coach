package vscodefront

import "bytes"

// blockLines joins the lines of a block: as they are for |, and folded into one line for >.
type blockLines struct {
	isFolded bool
	// keep says what becomes of the line ends at the block's end: c keeps one, - none, + all.
	keep byte
	text keptText
	// count is how many lines there are, trailing how many blank ones end them, and hasText marks one that is not empty.
	count, trailing int
	hasText         bool
	fold            foldState
}

func (b *blockLines) add(line []byte) {
	if b.isFolded {
		b.fold.add(&b.text, line, b.count)
	} else {
		if b.count > 0 {
			b.text.add('\n')
		}
		b.text.add(line...)
	}
	b.count++
	b.trailing++
	if len(line) > 0 {
		b.trailing, b.hasText = 0, true
	}
}

// ended returns the block's text with its last line ends as keep says.
func (b *blockLines) ended() []byte {
	text := keptText(bytes.TrimRight(b.text, "\n"))
	ends := 0
	switch {
	case b.keep == '+':
		ends = b.trailing
		if b.hasText {
			ends++
		}
	case b.keep == 'c' && b.hasText:
		ends = 1
	}
	for range min(ends, keptBytes) {
		text.add('\n')
	}
	return text
}

// foldState is what folding remembers of the lines before: whether the last one started with white space, whether a blank
// one came since, and whether any text did.
type foldState struct{ wasIndented, afterBlank, hasText bool }

func (f *foldState) add(text *keptText, line []byte, index int) {
	if len(line) == 0 {
		text.add('\n')
		f.afterBlank = true
		return
	}
	isIndented := line[0] == ' ' || line[0] == '\t'
	switch {
	case index == 0:
	case f.afterBlank && f.hasText && (f.wasIndented || isIndented), !f.afterBlank && (f.wasIndented || isIndented):
		text.add('\n')
	case !f.afterBlank:
		text.add(' ')
	}
	text.add(line...)
	f.wasIndented, f.afterBlank, f.hasText = isIndented, false, true
}
