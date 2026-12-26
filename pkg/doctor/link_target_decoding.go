package doctor

import (
	"html"
	"strings"
)

// withoutEscapes decodes what CommonMark decodes in a link's target: a backslash before ASCII punctuation is dropped,
// and an entity such as &amp; or &#38; becomes its character. An escaped / is a /, but no \ becomes one (AC-5.2).
// It counts what it reads with charge, and stops once that returns false.
func withoutEscapes(target string, charge func(int) bool) string {
	if strings.IndexByte(target, '\\') < 0 && strings.IndexByte(target, '&') < 0 {
		return target
	}
	var plain strings.Builder
	read := longRead{charge: charge}
	for at := 0; at < len(target) && read.upTo(at); {
		text, length := target[at:at+1], 1
		switch c := target[at]; {
		case c == '\\' && at+1 < len(target) && isASCIIPunctuation(target[at+1]):
			text, length = target[at+1:at+2], 2
		case c == '&':
			if decoded, size := entityAt(target[at:]); size > 0 {
				text, length = decoded, size
			}
		}
		plain.WriteString(text)
		at += length
	}
	read.end(len(target))
	return plain.String()
}

// maxEntityLength is longer than any entity HTML names or numbers, so a target of many & costs a bounded read for each.
const maxEntityLength = 40

// entityAt returns the character the entity at the start of text stands for and how long the entity is, or a length of
// 0 when there is none. Unlike HTML, CommonMark needs the semicolon.
func entityAt(text string) (string, int) {
	end := strings.IndexByte(text[:min(len(text), maxEntityLength)], ';')
	if end < 0 {
		return "", 0
	}
	entity := text[:end+1]
	decoded := html.UnescapeString(entity)
	if strings.HasSuffix(decoded, ";") && decoded != ";" {
		return "", 0
	}
	return decoded, len(entity)
}

// percentDecoded decodes each percent sign and two hex digits; any other percent sign stays. It counts
// what it reads as withoutEscapes does.
func percentDecoded(address string, charge func(int) bool) string {
	if strings.IndexByte(address, '%') < 0 {
		return address
	}
	var decoded strings.Builder
	read := longRead{charge: charge}
	for at := 0; at < len(address) && read.upTo(at); {
		c, length := firstDecoded(address[at:])
		decoded.WriteByte(c)
		at += length
	}
	read.end(len(address))
	return decoded.String()
}

// firstDecoded returns the byte address starts with, percent-decoded, and how many bytes of address spell it.
func firstDecoded(address string) (c byte, length int) {
	if address[0] == '%' && len(address) > 2 {
		if value, ok := hexValue([]byte(address[1:3])); ok {
			return byte(value), 3
		}
	}
	return address[0], 1
}
