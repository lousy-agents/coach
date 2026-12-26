package doctor

import (
	"strings"
	"unicode/utf8"
)

// runeClass is a set of characters, as pairs of a first and a last one.
type runeClass struct {
	negated bool
	ranges  [][2]rune
}

func (c runeClass) holds(char rune) bool {
	if c.negated && char == '/' {
		return false
	}
	for _, each := range c.ranges {
		if each[0] <= char && char <= each[1] {
			return !c.negated
		}
	}
	return c.negated
}

// newRuneClass reads the text between [ and ], and reports false when it is no set doctor knows.
func newRuneClass(body string) (runeClass, bool) {
	class := runeClass{}
	if body != "" && body[0] == '^' {
		class.negated, body = true, body[1:]
	}
	for len(body) > 0 {
		first, size := utf8.DecodeRuneInString(body)
		body = body[size:]
		last := first
		if len(body) > 1 && body[0] == '-' {
			last, size = utf8.DecodeRuneInString(body[1:])
			body = body[1+size:]
		}
		if last < first {
			return runeClass{}, false
		}
		class.ranges = append(class.ranges, [2]rune{first, last})
	}
	return class, len(class.ranges) > 0
}

// class reads a set whose [ is read already. One with nothing in it but letters and other plain characters also stands
// for its own text, so [slug] takes in a folder of that name.
func (p *excludeParser) class() excludePart {
	body, _, closed := strings.Cut(p.rest(), "]")
	class, known := newRuneClass(body)
	if !closed || !known || strings.ContainsAny(body, `[/"`) {
		p.unknown = true
		return excludePart{}
	}
	p.at += len(body) + 1
	set := excludePart{kind: partClass, class: class}
	if strings.ContainsAny(body, "-*+?.^${}(|)") {
		return set
	}
	return excludePart{kind: partOneOf, parts: []excludePart{set, literalPart("[" + body + "]")}}
}
