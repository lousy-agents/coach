package semantics

import (
	"bytes"
	"slices"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// maxLiteralNULs bounds how many NUL bytes a TypeScript source may hold before it is taken for binary without being
// parsed. BOM-less UTF-16 is valid UTF-8 with a NUL in every other byte, and gotreesitter takes minutes to recover
// from a few hundred kilobytes of it.
const maxLiteralNULs = 1024

// nulStandIn replaces each NUL before parsing, because the grammar rejects a NUL anywhere. It is a printable
// non-space byte so that a JSX text holding only a NUL is still a text node.
const nulStandIn = '_'

// literalNULKinds are the node kinds in which the TypeScript compiler accepts a NUL.
var literalNULKinds = map[string]bool{
	"string":          true,
	"string_fragment": true,
	"escape_sequence": true,
	"template_string": true,
	"regex_pattern":   true,
	"comment":         true,
	"jsx_text":        true,
}

// maySpellNUL reports whether lang lets a source hold a NUL byte inside a literal or a comment. Go does not.
func maySpellNUL(lang Language) bool {
	return lang == LanguageTypeScript || lang == LanguageTSX
}

// isBinary reports whether content is refused before parsing. Whether the NULs of a TypeScript source that passes
// sit in literals is only known from its tree; see nulsOutsideLiterals.
func isBinary(content []byte, lang Language) bool {
	nuls := bytes.Count(content, []byte{0})
	if nuls == 0 {
		return false
	}
	return !maySpellNUL(lang) || nuls > maxLiteralNULs || !utf8.Valid(content)
}

// parseableContent returns content as the parser reads it, byte for byte the same length, and the offsets of the
// NUL bytes it stood in for.
func parseableContent(content []byte) ([]byte, []uint) {
	var offsets []uint
	for i, b := range content {
		if b == 0 {
			offsets = append(offsets, uint(i))
		}
	}
	if offsets == nil {
		return content, nil
	}
	return bytes.ReplaceAll(content, []byte{0}, []byte{nulStandIn}), offsets
}

// nulsOutsideLiterals reports whether any of offsets, in ascending order and all within n, has an innermost node
// that is not a literal or a comment.
func nulsOutsideLiterals(n engine.Node, offsets []uint) bool {
	var uncovered int
	for i := 0; i < int(n.ChildCount()) && len(offsets) > 0; i++ {
		child := n.Child(i)
		from, _ := slices.BinarySearch(offsets, child.StartByte())
		to, _ := slices.BinarySearch(offsets, child.EndByte())
		if from < to && nulsOutsideLiterals(child, offsets[from:to]) {
			return true
		}
		uncovered += from
		offsets = offsets[to:]
	}
	return uncovered+len(offsets) > 0 && !literalNULKinds[n.Kind()]
}
