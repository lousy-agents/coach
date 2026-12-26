package doctor

import "strings"

// slash returns what a / that is read already matches, with the ** segments after it: a/**/b takes in a/b, and a/**
// takes in a, but a*/** only what is below. Doctor does not know what a/**/ takes in before a group that may match no
// character, or before a second / and ** that end the pattern.
func (p *excludeParser) slash() excludePart {
	afterStar := strings.HasSuffix(p.text[:p.at], "*/")
	below := allOf(literalPart("/"), manyOf(partAny))
	switch {
	case !p.takeGlobstars():
		return literalPart("/")
	case p.at == len(p.text) && afterStar:
		return below
	case p.at == len(p.text):
		p.unknown = p.unknown || p.afterGlobstar
		return maybe(below)
	}
	p.afterGlobstar = true
	return allOf(literalPart("/"), maybe(allOf(manyOf(partAny), literalPart("/"))))
}

// takeGlobstars moves past the ** segments that come next, each with the / after it, and reports whether there are any. A
// / that ends the pattern stays, to be matched as one, so such a pattern takes in no file.
func (p *excludeParser) takeGlobstars() bool {
	start := p.at
	for p.take("**/") {
	}
	if p.rest() == "**" {
		p.at = len(p.text)
	} else if p.at > start && p.rest() == "" {
		p.at--
	}
	return p.at > start
}
