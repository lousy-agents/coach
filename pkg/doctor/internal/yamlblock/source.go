package yamlblock

import (
	"bytes"
	"io"
	"strings"
	"unicode/utf8"
)

// chunk is how many bytes the parser takes from a source at a time, and ticksPerChunk how often each calls tick: between two
// chunks the parser may do as much work as going over a few thousand bytes takes.
const chunk, ticksPerChunk = 256, 64

// source gives a block's text to the parser a chunk at a time, and stops when tick says so.
type source struct {
	// block is the caller's bytes, without a leading byte-order mark, which skipped counts.
	block   []byte
	skipped int
	rest    string
	tick    func() bool
	stopped bool
}

var byteOrderMark = []byte("\ufeff")

func newSource(block []byte, tick func() bool) (*source, error) {
	body := bytes.TrimPrefix(block, byteOrderMark)
	if bytes.IndexByte(body, 0) >= 0 {
		return nil, ErrSyntax
	}
	text, ok := replaceCharacters(body)
	if !ok {
		return nil, ErrUnsupported
	}
	return &source{block: body, skipped: len(block) - len(body), rest: text, tick: tick}, nil
}

func (s *source) Read(p []byte) (int, error) {
	if s.rest == "" {
		return 0, io.EOF
	}
	for range ticksPerChunk {
		if !s.going() {
			return 0, ErrStopped
		}
	}
	n := copy(p[:min(len(p), chunk)], s.rest)
	s.rest = s.rest[n:]
	return n, nil
}

// going counts a step of work and reports whether the reading may go on.
func (s *source) going() bool {
	s.stopped = s.stopped || !s.tick()
	return !s.stopped
}

// standIns is where the characters that stand for others start, at the end of a plane for private use. The parser refuses
// control characters, and ends a line at U+0085, U+2028 and U+2029, where Bun's takes them all for text.
const standIns = 0x10F700

// replacedAbove holds the characters above U+00FF that a stand-in is needed for, in the order of their stand-ins.
const replacedAbove = "\u2028\u2029\ufeff\ufffe\uffff"

// replaceCharacters returns block with a stand-in for each character that needs one and U+FFFD for each byte that is not
// valid UTF-8. It reports false when block holds one of the stand-ins itself.
func replaceCharacters(block []byte) (string, bool) {
	var b strings.Builder
	b.Grow(len(block))
	for i := 0; i < len(block); {
		r, size := utf8.DecodeRune(block[i:])
		i += size
		if isStandIn(r) {
			return "", false
		}
		b.WriteRune(standInFor(r))
	}
	return b.String(), true
}

func isStandIn(r rune) bool { return r >= standIns && r < standIns+0x100+rune(len(replacedAbove)) }

func standInFor(r rune) rune {
	switch {
	case r < 0x20 && r != '\t' && r != '\n' && r != '\r', r > 0x7F && r < 0xA0:
		return standIns + r
	case r < 0x2028:
		return r
	}
	if at := strings.IndexRune(replacedAbove, r); at >= 0 {
		return standIns + 0x100 + rune(at)
	}
	return r
}

// restoreCharacters puts back what replaceCharacters replaced.
func restoreCharacters(text string) string {
	if !strings.Contains(text, "\U0010F700"[:2]) {
		return text
	}
	return strings.Map(func(r rune) rune {
		switch {
		case !isStandIn(r):
			return r
		case r < standIns+0x100:
			return r - standIns
		}
		original, _ := utf8.DecodeRuneInString(replacedAbove[r-standIns-0x100:])
		return original
	}, text)
}
