package doctor

import (
	"path"
	"strings"
)

func (r *mentionReader) readOutside(token mentionToken, name string, status EdgeStatus) bool {
	if status == EdgePathTraversal && name == token.path && !r.isHidden(token) {
		switch beside, ok := r.beside(name); {
		case !ok:
			return false
		case beside == besideFile:
			r.note(mentionBeside, token, token.path)
			return true
		case beside == besideCommand:
			return r.readUnnamed(token, name, token.path)
		}
	}
	if status == EdgeSymlinkOutside || isClearlyPath(name) && path.Base(cleanedImport(name)) != ".." {
		r.noteOutside(token, name, status)
	}
	return true
}

// isShellCommand reports a mention in a code span with a ! before it, a command that Claude Code runs and puts the output
// of in its place.
func (r *mentionReader) isShellCommand(token mentionToken) bool {
	span, inSpan := rangeAt(r.plain().skips, token.start)
	return inSpan && span.start > 0 && r.text[span.start-1] == '!' && r.text[span.start] == '`'
}

// noteOutside notes a mention of a file outside the tree.
func (r *mentionReader) noteOutside(token mentionToken, name string, status EdgeStatus) {
	if r.isShellCommand(token) {
		return
	}
	mention := outsideMention{brokenMention: r.broken(mentionAlias, token, token.path), reason: outsideReasons[status], inCode: r.isHidden(token)}
	if alias, isAlias := strings.CutPrefix(name, "/"); isAlias {
		mention.alias = alias
		r.reading.aliases = append(r.reading.aliases, alias)
	}
	r.reading.outside = append(r.reading.outside, mention)
}
