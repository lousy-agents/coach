package doctor

import (
	"bytes"
	"cmp"
)

// importToken is one Claude @import in a file's text. line and column place its @, a BOM not counted, and written is it as
// written, @ included, cut to what a report can quote; length is its whole length (OQ-13). Nothing here keeps the file's
// bytes.
type importToken struct {
	line, column, length int
	written              []byte
	// target is the path Claude Code loads for it. tooLong marks one longer than maxImportTargetBytes; target then holds
	// only enough of it for the report's cut copies.
	target  string
	tooLong bool
	// looksLikePath is false for a token such as @types/node that is not clearly a path, and namesFolder true for one with a
	// slash at its end.
	looksLikePath, namesFolder bool
	// meaning is what the token is when no file has its path.
	meaning missingMeans
	// hidden marks a token in code, a comment or other HTML, or a link's title or address, in a place whose whole text
	// Claude Code reads for imports all the same: it is an import if it names a file, and never one to report as missing.
	hidden bool
	readIn itemReading
	// unmarked is target without the punctuation after it, when there is any, and Claude Code then loads nothing for
	// target, whatever it names. It leaves such punctuation out only after .md, and target then has none.
	unmarked string
	// starts are the shorter paths that the text may mean when no file has target, and beforeColon is the one before
	// a line number or a name, or empty.
	starts      []pathStart
	beforeColon pathStart
	// aside is EdgeGlued for an @ right after a character that keeps Claude Code from reading an import there, EdgeInHTML for
	// one in an HTML block, and empty for any that is an import when it names a file. When it is not empty, only starts say
	// which path the text means.
	aside EdgeStatus
	// uncut is the path as it would be if the backslash that ends target did not end it, when that clearly is a path.
	uncut string
}

func (t importToken) hasAside() bool { return t.aside != "" }

// name is the path without the punctuation after it.
func (t importToken) name() string { return cmp.Or(t.unmarked, t.target) }

// rangeOf places the first length bytes of the token.
func (t importToken) rangeOf(length int) Range {
	return Range{StartLine: t.line, EndLine: t.line, StartColumn: t.column, EndColumn: t.column + length}
}

// importTokens is what one file holds: its tokens, at most maxTokens of them besides hidden ones and those with an aside, and whether it held
// more.
type importTokens struct {
	tokens  []importToken
	leftOut bool
}

// maxImportTargetBytes bounds the path of a token the run resolves, as Linux's PATH_MAX bounds a path: no longer path
// names a file there or on macOS.
const maxImportTargetBytes = 4096

// findImportTokens returns the Claude @import tokens in text from the byte body on, where its frontmatter ends, by Claude
// Code's grammar (docs/doctor/spec.md, "Imports"; docs/doctor/claude-code-imports.md). text is the file's content, with
// its BOM, which is no white space to Claude Code's Markdown, so no block starts right after one. It keeps at most
// maxTokens tokens that are not hidden. It calls tick as it scans, and stops, keeping none, when tick returns false.
func findImportTokens(text []byte, body int, maxTokens int, tick func() bool) importTokens {
	scan := importScan{
		lineCursor: newLineCursor(text), workMeter: workMeter{tick: tick}, labels: linkLabels{}, maxTokens: maxTokens,
		asides: map[asideNames]bool{},
	}
	if !mayHoldImport(text[body:]) {
		scan.charge(len(text) - body)
		return importTokens{}
	}
	scan.readBlocks(body)
	for _, passage := range scan.passages {
		if scan.stopped || scan.found.leftOut {
			break
		}
		scan.readPassage(passage)
	}
	if scan.stopped {
		return importTokens{}
	}
	return scan.found
}

// importScan reads one file for imports in two passes: its blocks, for the text that can hold an import and for its link
// definitions, which can stand below a link that uses them, and then each such text.
type importScan struct {
	lineCursor
	workMeter
	labels    linkLabels
	passages  []importPassage
	maxTokens int
	// mentions counts the tokens found that are not hidden. Hidden ones are not counted toward maxTokens, since most name
	// packages in a command and few are imports.
	mentions int
	// asides holds what the tokens with an aside that are kept name, one for each.
	asides map[asideNames]bool
	found  importTokens
}

// importPassage is a paragraph or heading that may hold an import. Its text starts at from, past any link definitions.
type importPassage struct {
	lines []proseLines
	from  int
	kind  proseKind
}

// prose returns the passage's text. The parts of a line that comments cut are read as if the comments were not there.
func (p importPassage) prose(text []byte) markdownProse {
	if p.kind == afterComment {
		return newMarkdownProse(text, p.lines, "")
	}
	return newMarkdownProse(text, p.lines, "\n")
}

func (s *importScan) readBlocks(body int) {
	blocks := markdownBlocks{text: s.text, from: body, asClaude: true, prose: func(lines []proseLines, kind proseKind) {
		passage := importPassage{kind: kind}
		if (kind == plainParagraph || kind == itemParagraph) && bytes.HasPrefix(s.text[lines[0].start:], []byte("[")) {
			passage.from = s.labels.takeDefinitions(definitionText(s.text, lines), s.charge)
		}
		if mayHoldImport(s.text[lines[0].start:lines[len(lines)-1].end]) {
			passage.lines = append(passage.lines, lines...)
			s.passages = append(s.passages, passage)
		}
	}}
	blocks.scan(s.charge)
}

// mayHoldImport reports text with an @ that is not right after an ASCII letter or digit, as in an email address.
func mayHoldImport(text []byte) bool {
	for at := 0; ; at++ {
		found := bytes.IndexByte(text[at:], '@')
		if found < 0 {
			return false
		}
		at += found
		if at == 0 || !isASCIIAlphanumeric(text[at-1]) {
			return true
		}
	}
}
