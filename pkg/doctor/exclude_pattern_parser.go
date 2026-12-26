package doctor

import (
	"strings"
	"unicode/utf8"
)

// excludeParser reads an exclude pattern from its start to its end, once.
type excludeParser struct {
	text string
	at   int
	// depth is how many groups what comes next is inside.
	depth int
	// afterGlobstar is set right after a /**/ and any / that follow it.
	afterGlobstar bool
	// unknown is set at syntax doctor does not know, which ends the reading.
	unknown bool
	tick    func() bool
}

func (p *excludeParser) rest() string { return p.text[p.at:] }

// take moves past token if it comes next.
func (p *excludeParser) take(token string) bool {
	if !strings.HasPrefix(p.rest(), token) {
		return false
	}
	p.at += len(token)
	return true
}

// pattern reads the whole pattern.
func (p *excludeParser) pattern() excludePart {
	whole := excludePart{kind: partAll}
	if p.takeGlobstars() {
		if p.at == len(p.text) {
			return manyOf(partAny)
		}
		whole.parts = append(whole.parts, maybe(allOf(manyOf(partAny), literalPart("/"))))
	}
	for p.at < len(p.text) && !p.unknown {
		if p.rest()[0] == '/' {
			p.at++
			whole.parts = append(whole.parts, p.slash())
			continue
		}
		piece := p.piece()
		p.unknown = p.unknown || p.afterGlobstar && !piece.isStar() && piece.mayBeEmpty()
		p.afterGlobstar = false
		whole.parts = append(whole.parts, piece)
	}
	return whole
}

// piece reads one character, wildcard, set or group.
func (p *excludeParser) piece() excludePart {
	if !p.tick() {
		p.unknown = true
		return excludePart{}
	}
	if group, found := p.group(); found {
		return group
	}
	char, size := utf8.DecodeRuneInString(p.rest())
	p.at += size
	switch char {
	case '*':
		p.unknown = p.unknown || strings.HasPrefix(p.rest(), "*") || strings.HasPrefix(p.rest(), "(")
		return manyOf(partNotSlash)
	case '?':
		return excludePart{kind: partNotSlash}
	case '[':
		return p.class()
	case '+':
		p.unknown = p.unknown || p.at > 1 && strings.IndexByte("])}{,?", p.text[p.at-2]) >= 0
	case '"', '|', '(', ')', ']', '}', '{', utf8.RuneError:
		p.unknown = true
	}
	return excludePart{kind: partRune, char: char}
}
