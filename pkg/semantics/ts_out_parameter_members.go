package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// tsDeclaredOutParameter is a parameter that a void function declares as an
// output, and the members that its own annotation declares readonly. Only an
// inline object type is read for members: a named interface or a type alias
// would need a lookup, and a nested inline type is past the first level.
type tsDeclaredOutParameter struct {
	readonlyMembers map[string]bool
}

// contradictedBy reports whether written, the target of a write, assigns
// directly to a member that the parameter's annotation declares readonly:
// `cfg.name = x`, `cfg["name"] = x`, `cfg.count++` or `delete cfg.name` with
// `readonly name` in the annotation, with the parameter in parentheses or
// non-null. Such a write contradicts the declared contract, so it is not an
// output. A write through a readonly member (`cfg.list[0] = x`), a write whose
// key is not a string literal (`cfg[key] = x`), a call (written is nil) and a
// write to a member that is not readonly are not contradicted: the member's
// binding is readonly, and what it holds, the value of an index and every
// other member are not.
func (p tsDeclaredOutParameter) contradictedBy(written engine.Node, source []byte) bool {
	object, member, ok := tsWrittenMember(written, source)
	return ok && object.Kind() == "identifier" && p.readonlyMembers[member]
}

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
// other node: two spellings of one value (an escape sequence and the character it stands for) are two keys.
func tsStringKey(literal engine.Node, source []byte) (string, bool) {
	if literal == nil || literal.Kind() != "string" {
		return "", false
	}
	text := ""
	for i := 0; i < literal.ChildCount(); i++ {
		if child := literal.Child(i); child.Kind() == "string_fragment" {
			text = child.Utf8Text(source)
		}
	}
	return text, true
}

// tsReadonlyMembers names the members that declared, when it is an inline
// object type, declares with the readonly modifier. Any other type has no
// property signature among its children.
func tsReadonlyMembers(declared engine.Node, source []byte) map[string]bool {
	members := map[string]bool{}
	for i := 0; i < declared.ChildCount(); i++ {
		if name, ok := tsReadonlyMemberName(declared.Child(i), source); ok {
			members[name] = true
		}
	}
	return members
}

// tsReadonlyMemberName returns the name of member when it is a property
// signature that carries the readonly modifier; its key is a name or a string
// literal.
func tsReadonlyMemberName(member engine.Node, source []byte) (string, bool) {
	if member.Kind() != "property_signature" {
		return "", false
	}
	readonly, named := false, false
	name := ""
	for i := 0; i < member.ChildCount(); i++ {
		switch child := member.Child(i); child.Kind() {
		case "readonly":
			readonly = true
		case "property_identifier":
			name, named = child.Utf8Text(source), true
		case "string":
			name, named = tsStringKey(child, source)
		}
	}
	return name, readonly && named
}
