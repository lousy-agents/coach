package doctor

import "strings"

// maxRuleIDBytes bounds a custom rule's id, which every one of its findings and notices carries.
const maxRuleIDBytes = 128

// builtinNamespace is the namespace of the built-in rules' ids (DR-12).
const builtinNamespace = "doctor"

// wellFormedRuleID reports an id of two or more "/"-separated segments, within maxRuleIDBytes.
func wellFormedRuleID(id string) bool {
	if len(id) > maxRuleIDBytes {
		return false
	}
	segments := strings.Split(id, "/")
	if len(segments) < 2 {
		return false
	}
	for _, segment := range segments {
		if !wellFormedRuleSegment(segment) {
			return false
		}
	}
	return true
}

// wellFormedRuleSegment reports a segment of ASCII letters, digits, ".", "_" and "-" that starts with a letter or digit,
// so an id never holds a ":", which separates the parts of a finding's id, a space or a byte a reader could misread.
func wellFormedRuleSegment(segment string) bool {
	if segment == "" || !isASCIIAlphanumeric(segment[0]) {
		return false
	}
	for i := 1; i < len(segment); i++ {
		if c := segment[i]; !isASCIIAlphanumeric(c) && c != '.' && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// inBuiltinNamespace reports an id whose namespace is doctor in any ASCII case, since a reader would take
// "Doctor/x" for a built-in rule too.
func inBuiltinNamespace(id string) bool {
	namespace, _, _ := strings.Cut(id, "/")
	return strings.EqualFold(namespace, builtinNamespace)
}
