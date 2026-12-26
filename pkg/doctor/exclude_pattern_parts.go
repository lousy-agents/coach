package doctor

import "slices"

// partKind is what one part of an exclude pattern matches.
type partKind int8

const (
	// partRune matches one character, partClass one of a set, partNotSlash any but a /, and partAny any at all.
	partRune partKind = iota
	partClass
	partNotSlash
	partAny
	// partAll matches its parts one after another, and partOneOf one of them.
	partAll
	partOneOf
	// partMaybe, partMany and partSome match their one part at most once, any number of times, and at least once.
	partMaybe
	partMany
	partSome
)

// excludePart is a part of an exclude pattern.
type excludePart struct {
	kind  partKind
	char  rune
	class runeClass
	parts []excludePart
}

func literalPart(text string) excludePart {
	whole := excludePart{kind: partAll}
	for _, char := range text {
		whole.parts = append(whole.parts, excludePart{kind: partRune, char: char})
	}
	return whole
}

func manyOf(kind partKind) excludePart {
	return excludePart{kind: partMany, parts: []excludePart{{kind: kind}}}
}

func allOf(parts ...excludePart) excludePart { return excludePart{kind: partAll, parts: parts} }

func maybe(part excludePart) excludePart {
	return excludePart{kind: partMaybe, parts: []excludePart{part}}
}

// isStar reports a * on its own.
func (p excludePart) isStar() bool { return p.kind == partMany && p.parts[0].kind == partNotSlash }

// mayBeEmpty reports a part that matches no character too. No partSome does, since doctor knows none with an empty choice.
func (p excludePart) mayBeEmpty() bool {
	switch p.kind {
	case partMaybe, partMany:
		return true
	case partOneOf:
		return slices.ContainsFunc(p.parts, excludePart.mayBeEmpty)
	case partAll:
		return !slices.ContainsFunc(p.parts, func(part excludePart) bool { return !part.mayBeEmpty() })
	}
	return false
}
