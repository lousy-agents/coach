package doctor

import (
	"bytes"
)

// importToken is one Claude @import in a file's text, with the BOM dropped: text[start:end] runs from its @ to the end
// of its path, which path holds as written, escaped spaces included, copied so the token never keeps the file's bytes.
// line and column place its @ (OQ-13).
type importToken struct {
	start, end   int
	line, column int
	path         []byte
	// tooLong marks a path longer, unescaped, than maxImportTargetBytes; path then holds only enough of it for the
	// report's cut copies.
	tooLong bool
	// looksLikePath is false for a token such as @types/node that is not clearly a path: it is an import only if it
	// resolves to a file.
	looksLikePath bool
	midLine       bool
}

// importTokens is what one file holds: its tokens, at most maxTokens of them, and whether it held more.
type importTokens struct {
	tokens   []importToken
	leftOut  bool
	finished bool
}

// maxImportTargetBytes bounds the path of a token the run resolves, as Linux's PATH_MAX bounds a path: no longer path
// names a file there or on macOS, so the run copies at most this and one byte more of a token's path.
const maxImportTargetBytes = 4096

// findImportTokens returns the Claude @import tokens in text, by Claude Code's grammar (docs/doctor/spec.md,
// "Imports"): an @ at the start of a line or right after whitespace, followed by a path that runs to the next
// whitespace that is not an escaped space, outside fenced blocks and code spans, and not quoted. It keeps at most
// maxTokens tokens. It calls tick as it scans, and stops, with finished false, when tick returns false.
func findImportTokens(text []byte, maxTokens int, tick func() bool) importTokens {
	scan := tokenScan{text: text, tick: tick}
	code, ok := findCodeRegions(text, scan.charge)
	if !ok {
		return importTokens{}
	}
	scan.code = code
	return scan.tokens(maxTokens)
}

// tokenScan finds tokens in increasing order, so the code regions and the line count each move forward only and the
// whole scan reads each byte a fixed number of times.
type tokenScan struct {
	text      []byte
	tick      func() bool
	charged   int
	code      []codeRegion
	region    int
	line      int
	lineStart int
	countedTo int
	stopped   bool
}

// charge counts n bytes of scanning, one step for each readBytesPerCharge, and reports whether the scan may go on.
func (s *tokenScan) charge(n int) bool {
	s.charged += n
	for s.charged >= readBytesPerCharge {
		s.charged -= readBytesPerCharge
		if !s.tick() {
			s.stopped = true
			return false
		}
	}
	return !s.stopped
}

func (s *tokenScan) tokens(maxTokens int) importTokens {
	found := importTokens{tokens: []importToken{}}
	s.line = 1
	for from := 0; from < len(s.text); {
		at := bytes.IndexByte(s.text[from:], '@')
		if at < 0 {
			break
		}
		start := from + at
		token, end, ok := s.tokenAt(start)
		if !s.charge(end-from) || !s.tick() {
			return importTokens{}
		}
		from = end
		if !ok {
			continue
		}
		if len(found.tokens) == maxTokens {
			found.leftOut = true
			break
		}
		found.tokens = append(found.tokens, token)
	}
	found.finished = true
	return found
}

// tokenAt reads the token whose @ is at start, and returns where the scan goes on: past the token's path, which a
// later @ cannot start inside, or past the @ when there is no token.
func (s *tokenScan) tokenAt(start int) (importToken, int, bool) {
	if !s.followsWhitespace(start) || !startsPath(s.text, start+1) {
		return importToken{}, start + 1, false
	}
	end := pathEnd(s.text, start+1)
	path := s.text[start+1 : end]
	if s.insideCode(start) || isQuotedPath(path) {
		return importToken{}, end, false
	}
	line, column := s.positionOf(start)
	atLineStart := start == 0 || s.text[start-1] == '\n'
	tooLong := len(path)-bytes.Count(path, []byte(`\ `)) > maxImportTargetBytes
	kept := path
	if tooLong {
		kept = path[:min(len(path), 2*maxRepositoryTextBytes+2)]
	}
	return importToken{
		start: start, end: end, line: line, column: column, path: bytes.Clone(kept), tooLong: tooLong,
		looksLikePath: looksLikePath(path, atLineStart), midLine: !atLineStart,
	}, end, true
}
