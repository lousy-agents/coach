package doctor

import "strings"

// groupKinds are the openings of a group in parentheses, and how often each matches it.
var groupKinds = []struct {
	opening string
	kind    partKind
}{{"@(", partOneOf}, {"+(", partSome}, {"*(", partMany}, {"?(", partMaybe}, {"(", partOneOf}}

// group reads a group that comes next, {a,b} or one in parentheses. ok is false when none does.
func (p *excludeParser) group() (part excludePart, ok bool) {
	if p.take("{") {
		return p.braces(), true
	}
	if strings.HasPrefix(p.rest(), "!(") {
		p.unknown = true
		return excludePart{}, true
	}
	for _, each := range groupKinds {
		if p.take(each.opening) {
			return p.parentheses(each.kind), true
		}
	}
	return excludePart{}, false
}

// parentheses reads a group whose opening is read already. What picomatch makes of a wildcard or an empty choice in a
// repeated one, of a ? at the start of a choice, and of ^, $ and +, differs from what they mean elsewhere.
func (p *excludeParser) parentheses(kind partKind) excludePart {
	start := p.at
	choices := p.choices('|', ')')
	if p.unknown {
		return excludePart{}
	}
	body := "|" + p.text[start:p.at]
	repeated := kind == partMany || kind == partSome
	p.unknown = strings.Contains(body, "|?") || strings.ContainsAny(body, "^$+") || repeated && (strings.ContainsAny(body, "*?[{(") || choices.mayBeEmpty()) ||
		strings.IndexAny(p.rest(), "*?{(") == 0
	if kind == partOneOf {
		return choices
	}
	return excludePart{kind: kind, parts: []excludePart{choices}}
}

// braces reads {a,b}, whose { is read already. {a} stands for itself. Doctor does not know a range such as {a..e}.
func (p *excludeParser) braces() excludePart {
	start := p.at
	choices := p.choices(',', '}')
	body := p.text[start:p.at]
	if len(choices.parts) > 1 {
		p.unknown = p.unknown || strings.Contains(body, "..")
		return choices
	}
	p.unknown = p.unknown || strings.ContainsAny(body, ".*?[{(")
	return literalPart("{" + body)
}

// maxGroupDepth is how deep groups can lie in one another, far deeper than in any real pattern. The text of each is gone
// through again for every group around it.
const maxGroupDepth = 32

// choices reads what separator divides, up to closing.
func (p *excludeParser) choices(separator, closing byte) excludePart {
	p.depth++
	defer func() { p.depth-- }()
	p.unknown = p.unknown || p.depth > maxGroupDepth
	choices := excludePart{kind: partOneOf, parts: []excludePart{{kind: partAll}}}
	for !p.unknown {
		if p.at == len(p.text) {
			p.unknown = true
			break
		}
		switch char := p.text[p.at]; char {
		case closing:
			p.at++
			return choices
		case separator:
			p.at++
			choices.parts = append(choices.parts, excludePart{kind: partAll})
		default:
			last := &choices.parts[len(choices.parts)-1]
			last.parts = append(last.parts, p.piece())
		}
	}
	return choices
}
