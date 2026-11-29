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
// `cfg.name = x`, `cfg.count++` or `delete cfg.name` with `readonly name` in
// the annotation. Such a write contradicts the declared contract, so it is
// not an output. A write through a readonly member (`cfg.list[0] = x`), a
// call (written is nil) and a write to a member that is not readonly are
// not contradicted: the member's binding is readonly, and what it holds,
// and every other member, is not.
func (p tsDeclaredOutParameter) contradictedBy(written engine.Node, source []byte) bool {
	if written == nil || written.Kind() != "member_expression" || len(p.readonlyMembers) == 0 {
		return false
	}
	object, property := written.ChildByFieldName("object"), written.ChildByFieldName("property")
	if object == nil || property == nil || object.Kind() != "identifier" {
		return false
	}
	return p.readonlyMembers[property.Utf8Text(source)]
}

// tsReadonlyMembers names the members that declared, when it is an inline
// object type, declares with the readonly modifier.
func tsReadonlyMembers(declared engine.Node, source []byte) map[string]bool {
	if declared.Kind() != "object_type" {
		return nil
	}
	members := map[string]bool{}
	for i := 0; i < declared.ChildCount(); i++ {
		if name, ok := tsReadonlyMemberName(declared.Child(i), source); ok {
			members[name] = true
		}
	}
	return members
}

// tsReadonlyMemberName returns the name of member when it is a property
// signature that carries the readonly modifier.
func tsReadonlyMemberName(member engine.Node, source []byte) (string, bool) {
	if member.Kind() != "property_signature" {
		return "", false
	}
	readonly := false
	name := ""
	for i := 0; i < member.ChildCount(); i++ {
		switch child := member.Child(i); child.Kind() {
		case "readonly":
			readonly = true
		case "property_identifier":
			name = child.Utf8Text(source)
		}
	}
	return name, readonly && name != ""
}
