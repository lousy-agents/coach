package doctor

import (
	"bytes"
	"unicode/utf8"
)

// pathStart is the start of what a token's text holds that ends as the name of a file does, before text that is likely
// none of the name: name is the path it names, and length what it takes of the text.
type pathStart struct {
	name   string
	length int
	// isGlued is set when a quote or a character beyond ASCII comes after it, which Claude Code does not leave out.
	isGlued bool
	// isLoose is set when other text of ASCII comes after it, so that only a file there says that the path ends here.
	isLoose bool
}

// pathStarts returns the starts of written, a token's text after its @, that may be the path the text means, as
// pathEnds takes them: each that ends in an extension Claude Code loads, before marks, a quote or a character beyond ASCII,
// or before one of closingMarks. withWhole takes written itself too.
func pathStarts(written []byte, withWhole bool) []pathStart {
	written, _, _ = bytes.Cut(written[:min(len(written), maxImportTargetBytes)], []byte{'#'})
	longest := len(written)
	if !withWhole {
		longest--
	}
	ends := pathEnds(longest, func(at int) bool {
		return isASCIIAlphanumeric(written[at-1]) && (at == len(written) || !isASCIIAlphanumeric(written[at])) &&
			endsInTextExtension(written[:at]) && (mayEndPath(written[at:]) || bytes.IndexByte([]byte(closingMarks), written[at]) >= 0)
	})
	starts := make([]pathStart, 0, len(ends))
	for _, end := range ends {
		isGlued := len(bytes.TrimLeft(written[end:], asciiMarks)) > 0
		starts = append(starts, pathStart{name: keptPath(importPath(written[:end])), length: end, isGlued: isGlued, isLoose: !mayEndPath(written[end:])})
	}
	return starts
}

// endsInTextExtension is hasTextExtension for a path whose length does not matter to what it costs.
func endsInTextExtension(path []byte) bool {
	return hasTextExtension(path[max(0, len(path)-maxTextExtensionLength-1):])
}

// asciiMarks are the marks of ASCII that may follow a path.
const asciiMarks = ".,;:!?()[]{}<>*_~|"

// closingMarks are the marks right before which a path may end whatever comes after them, such as the | of a table's cell.
const closingMarks = "|)]}>,;("

// mayEndPath reports whether after, the text right after a path, is likely none of it: marks, if any, and then nothing, a
// quote or a character beyond ASCII. An apostrophe and a letter, as in 's, are no quote.
func mayEndPath(after []byte) bool {
	after = bytes.TrimLeft(after, asciiMarks)
	return len(after) == 0 || after[0] >= utf8.RuneSelf || after[0] == '"' || after[0] == '\'' && (len(after) == 1 || !isASCIIAlphanumeric(after[1]))
}

// withoutGluedText returns token with the path it has before the text that Claude Code takes for a part of the name, when
// only that path reads as a file's (consensus panel rounds 29, Q2, and 31, Q2).
func (t importToken) withoutGluedText() (importToken, bool) {
	if t.meaning != meansNothing && t.meaning != meansNoText {
		return t, false
	}
	for _, start := range t.starts {
		if meaning := meaningOfMissing([]byte(start.name)); start.isGlued && !start.isLoose && meaning != meansNothing {
			t.unmarked, t.meaning = start.name, meaning
			return t, true
		}
	}
	return t, false
}
