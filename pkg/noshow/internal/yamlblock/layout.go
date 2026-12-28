package yamlblock

import (
	"slices"

	"go.yaml.in/yaml/v4"
)

// layoutCheck goes through a document for what this parser takes and Bun's does not: a line inside quotes, or between
// brackets or braces, that is indented no deeper than the mapping or list that holds it, and a tag that starts with a mark.
// It also counts the aliases, and finds one inside what it stands for.
type layoutCheck struct {
	source  *source
	places  *places
	broken  bool
	cyclic  bool
	aliases int
	// above holds the lists and mappings that hold the node at hand.
	above []*yaml.Node
	// line is the line of the last node between brackets or braces.
	line int
}

// node checks n, which lies in a list or mapping whose own lines start indent spaces in; inFlow says that brackets or
// braces hold it.
func (c *layoutCheck) node(n *yaml.Node, indent int, inFlow bool) {
	if n == nil || c.broken || !c.source.going() {
		return
	}
	if inFlow && n.Line != c.line {
		c.line = n.Line
		c.broken = c.places.startsLine(n.Line, n.Column) && c.places.indentOf(n.Line) <= indent
	}
	c.broken = c.broken || hasRefusedTag(n)
	switch n.Kind {
	case yaml.AliasNode:
		c.aliases++
		c.cyclic = c.cyclic || slices.Contains(c.above, n.Alias)
	case yaml.ScalarNode:
		c.scalar(n, indent, inFlow)
	case yaml.SequenceNode, yaml.MappingNode:
		c.collection(n, indent, inFlow)
	}
}

func (c *layoutCheck) collection(n *yaml.Node, indent int, inFlow bool) {
	if n.Style&yaml.FlowStyle != 0 {
		inFlow, c.line = true, n.Line
	} else {
		indent = c.indentOf(n)
	}
	c.above = append(c.above, n)
	for _, part := range n.Content {
		c.node(part, indent, inFlow)
	}
	c.above = c.above[:len(c.above)-1]
}

// indentOf returns how many characters stand before each key or dash of n, a mapping or list with no brackets. One with an
// anchor or a tag starts on the line below it.
func (c *layoutCheck) indentOf(n *yaml.Node) int {
	if (n.Anchor != "" || n.Style&yaml.TaggedStyle != 0) && len(n.Content) > 0 {
		return c.places.indentOf(n.Content[0].Line)
	}
	return n.Column - 1
}

// scalar checks each line of a value in quotes, or of any value between brackets, after its first.
func (c *layoutCheck) scalar(n *yaml.Node, indent int, inFlow bool) {
	quoted := n.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0
	if !quoted && !inFlow {
		return
	}
	start, end := scalarSpan(c.source.block, c.places.offset(n.Line, n.Column), n)
	for rest := c.source.block[start:end]; !c.broken; {
		_, after := cutLine(rest)
		if after == nil {
			return
		}
		spaces := leadingSpaces(after)
		isBlank := spaces == len(after) || after[spaces] == '\n' || after[spaces] == '\r'
		c.broken = !isBlank && spaces <= indent
		rest = after
	}
}

// hasRefusedTag reports a tag whose name starts with no letter, digit or dash, as in !**/*.ts, which Bun's parser takes for a
// mistake.
func hasRefusedTag(n *yaml.Node) bool {
	if n.Style&yaml.TaggedStyle == 0 || len(n.Tag) < 2 || n.Tag[0] != '!' {
		return false
	}
	first := n.Tag[1]
	isLetter := first|0x20 >= 'a' && first|0x20 <= 'z'
	return !isLetter && (first < '0' || first > '9') && first != '-' && first != '!' && first != '%'
}
