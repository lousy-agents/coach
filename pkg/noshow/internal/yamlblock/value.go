package yamlblock

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Value is a key's value.
type Value struct {
	node   *yaml.Node
	source *source
}

// Text returns the value's text when it is a string: quoted, a block, tagged, or plain text that YAML 1.2 does not read as
// null, a boolean or a number.
func (v Value) Text() (string, bool) { return stringOf(target(v.node)) }

// IsNull reports a value that is empty or null.
func (v Value) IsNull() bool {
	n := target(v.node)
	return n.Kind == yaml.ScalarNode && isPlain(n) && isCoreNull(n.Value)
}

// IsTrue reports the boolean true.
func (v Value) IsTrue() bool {
	n := target(v.node)
	return n.Kind == yaml.ScalarNode && isPlain(n) && strings.EqualFold(n.Value, "true") && isCoreBool(n.Value)
}

// IsList reports a list.
func (v Value) IsList() bool { return target(v.node).Kind == yaml.SequenceNode }

// HasItems reports a list with something in it.
func (v Value) HasItems() bool { return v.IsList() && len(target(v.node).Content) > 0 }

// Strings yields the value when it is a string, or each string in it when it is a list, those of the lists in it included,
// in order. Everything else is left out. at is where the string is written in the block, or where the alias for it is.
func (v Value) Strings(yield func(text string, at Span) bool) {
	places := newPlaces(v.source.block)
	v.strings(v.node, places, yield)
}

func (v Value) strings(n *yaml.Node, places *places, yield func(string, Span) bool) bool {
	if !v.source.going() {
		return false
	}
	named := target(n)
	if named.Kind == yaml.SequenceNode {
		return !slices.ContainsFunc(named.Content, func(item *yaml.Node) bool { return !v.strings(item, places, yield) })
	}
	text, ok := stringOf(named)
	if !ok {
		return true
	}
	start, end := scalarSpan(v.source.block, places.offset(n.Line, n.Column), n)
	return yield(text, Span{Start: v.source.skipped + start, End: v.source.skipped + end})
}

func stringOf(n *yaml.Node) (string, bool) {
	if n.Kind != yaml.ScalarNode || isPlain(n) && isCoreNonString(n.Value) {
		return "", false
	}
	return restoreCharacters(n.Value), true
}

const quotedStyles = yaml.SingleQuotedStyle | yaml.DoubleQuotedStyle | yaml.LiteralStyle | yaml.FoldedStyle

// isPlain reports a scalar with no quotes or block indicator, and no tag unless there is nothing but one, whose text alone
// says what type it has.
func isPlain(n *yaml.Node) bool {
	return n.Style&quotedStyles == 0 && (n.Style&yaml.TaggedStyle == 0 || n.Value == "")
}

// target is what n stands for: itself, or what an alias names.
func target(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode {
		return n.Alias
	}
	return n
}
