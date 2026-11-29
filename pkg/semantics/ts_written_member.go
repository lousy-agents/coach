package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// tsWrittenMember splits a write target into the object it writes through, past parentheses and non-null
// assertions, and the name of the member: a property name, or a string literal key with no escape sequence.
func tsWrittenMember(written engine.Node, source []byte) (object engine.Node, member string, ok bool) {
	if written == nil {
		return nil, "", false
	}
	object = tsWithoutWrappers(written.ChildByFieldName("object"))
	if object == nil {
		return nil, "", false
	}
	switch written.Kind() {
	case "member_expression":
		property := written.ChildByFieldName("property")
		if property == nil {
			return nil, "", false
		}
		return object, property.Utf8Text(source), true
	case "subscript_expression":
		member, ok = tsStringKey(written.ChildByFieldName("index"), source)
		return object, member, ok
	}
	return nil, "", false
}

// tsWithoutWrappers returns the expression inside any number of parentheses and non-null assertions.
func tsWithoutWrappers(expr engine.Node) engine.Node {
	for expr != nil && (expr.Kind() == "parenthesized_expression" || expr.Kind() == "non_null_expression") {
		expr = tsWrappedExpressionInner(expr)
	}
	return expr
}

// tsStringKey returns the text of a string literal in either kind of quotes, as it is written, and false for any
// other node and for a literal with an escape sequence, whose value this does not compute: two spellings of one
// value are two keys.
func tsStringKey(literal engine.Node, source []byte) (string, bool) {
	if literal == nil || literal.Kind() != "string" {
		return "", false
	}
	text := ""
	for i := 0; i < literal.ChildCount(); i++ {
		switch child := literal.Child(i); child.Kind() {
		case "string_fragment":
			text = child.Utf8Text(source)
		case "escape_sequence":
			return "", false
		}
	}
	return text, true
}
