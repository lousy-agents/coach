package semantics

import "github.com/lousy-agents/coach/pkg/semantics/internal/engine"

// insideJSXAttributeString is whether the byte at offset lies inside a string that is the value of a JSX attribute.
func insideJSXAttributeString(root engine.Node, offset uint) bool {
	node := root
	for node != nil {
		if node.Kind() == "string" && node.Parent() != nil && node.Parent().Kind() == "jsx_attribute" {
			return true
		}
		node = childContaining(node, offset)
	}
	return false
}

func childContaining(node engine.Node, offset uint) engine.Node {
	for i := 0; i < node.ChildCount(); i++ {
		if child := node.Child(i); child.StartByte() <= offset && offset < child.EndByte() {
			return child
		}
	}
	return nil
}
