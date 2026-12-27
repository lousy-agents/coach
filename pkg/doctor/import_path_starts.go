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
// or before what endsBefore takes. withWhole takes written itself too.
func pathStarts(written []byte, withWhole bool) []pathStart {
	written = withoutSection(written)
	longest := len(written)
	if !withWhole {
		longest--
	}
	ends := pathEnds(longest, func(at int) bool {
		return isPathEdge(written, at) && endsInTextExtension(written[:at]) && endsBefore(written[at:])
	})
	starts := make([]pathStart, 0, len(ends))
	for _, end := range ends {
		starts = append(starts, pathStartAt(written, end))
	}
	return starts
}

func pathStartAt(written []byte, end int) pathStart {
	return pathStart{
		name: keptPath(importPath(written[:end])), length: end,
		isGlued: len(bytes.TrimLeft(written[end:], asciiMarks)) > 0, isLoose: !mayEndPath(written[end:]),
	}
}

// withoutSection returns as much of written as a path can take, without a #section.
func withoutSection(written []byte) []byte {
	written, _, _ = bytes.Cut(written[:min(len(written), maxImportTargetBytes)], []byte{'#'})
	return written
}

// isPathEdge reports whether the last ASCII letter or digit of a word stands right before at.
func isPathEdge(written []byte, at int) bool {
	return isASCIIAlphanumeric(written[at-1]) && (at == len(written) || !isASCIIAlphanumeric(written[at]))
}

// bareStart returns the first start of written that may be the path of a file with no extension, as in Makefile's: there is
// at most one, since nothing in such a name says where it ends. withWhole takes written itself too.
func bareStart(written []byte, withWhole bool) []pathStart {
	written = withoutSection(written)
	for at := 1; at <= len(written); at++ {
		if !isPathEdge(written, at) || at < len(written) && !mayEndPath(written[at:]) && !startsNote(written[at:]) {
			continue
		}
		if len(extensionOf(written[:at])) > 0 || at == len(written) && !withWhole {
			break
		}
		return []pathStart{pathStartAt(written, at)}
	}
	return nil
}

// startBeforeColon returns the path before the first colon in written with a line number or a name right after it, such as
// src/app.ts in src/app.ts:12-20, src/app.ts:run and src/app.ts::run, or an empty one when it holds none.
func startBeforeColon(written []byte) pathStart {
	written = withoutSection(written)
	at := bytes.IndexByte(written, ':')
	if at < 1 {
		return pathStart{}
	}
	if after := bytes.TrimLeft(written[at:], ":"); len(after) == 0 || !isASCIIAlphanumeric(after[0]) && after[0] != '_' {
		return pathStart{}
	}
	return pathStart{name: keptPath(importPath(written[:at])), length: at}
}

// endsInTextExtension is hasTextExtension for a path whose length does not matter to what it costs.
func endsInTextExtension(path []byte) bool {
	return hasTextExtension(path[max(0, len(path)-maxTextExtensionLength-1):])
}

// asciiMarks are the marks of ASCII that may follow a path.
const asciiMarks = ".,;:!?()[]{}<>*_~|"

// closingMarks are the marks right before which a path may end whatever comes after them, such as the | of a table's cell.
const closingMarks = "|)]}>,;("

// endsBefore reports whether a path may end right before after, when a file has it: where mayEndPath says so, before one of
// closingMarks, a footnote's mark, or a second path that only marks, if anything, set apart (consensus panel round 34, Q3).
func endsBefore(after []byte) bool {
	return mayEndPath(after) || isOneOf(after[0], closingMarks) || startsNote(after) || joinsPath(after)
}

// startsNote reports text that starts as a footnote's mark does.
func startsNote(after []byte) bool { return bytes.HasPrefix(after, []byte("[^")) }

// joinsPath reports text that starts with an @ and a path, with nothing but marks before them.
func joinsPath(after []byte) bool {
	after = bytes.TrimLeft(after, joiningMarks)
	return len(after) > 1 && after[0] == '@' && startsPath(after[1:min(len(after), 3)])
}

// mayEndPath reports whether after, the text right after a path, is likely none of it: marks, if any, and then nothing, a
// quote, an apostrophe as in 's, or a character beyond ASCII.
func mayEndPath(after []byte) bool {
	after = bytes.TrimLeft(after, asciiMarks)
	return len(after) == 0 || after[0] >= utf8.RuneSelf || after[0] == '"' || after[0] == '\''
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
