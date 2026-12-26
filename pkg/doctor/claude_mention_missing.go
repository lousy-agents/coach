package doctor

import (
	"path"
	"strings"
)

// isThere reports whether name names a file from the root.
func (r *mentionReader) isThere(name string) (isFile, ok bool) {
	if name == "" {
		return false, true
	}
	target, ok := r.find(name, len(name) > maxImportTargetBytes)
	return ok && target.status == EdgeOK, ok
}

// isBeside reports whether name names a file from the folder of the command or skill.
func (r *mentionReader) isBeside(name string) (bool, bool) {
	return r.isThere("./" + path.Join(folderOf(r.path), name))
}

// readMissing notes why no file has the name of token, which stands in the text itself: first where it is a file that
// Claude Code misses, and then a name that no file has.
func (r *mentionReader) readMissing(token mentionToken, name string) bool {
	slashed := strings.ReplaceAll(name, `\`, "/")
	if name == token.path {
		if isBeside, ok := r.isBeside(name); isBeside || !ok {
			r.note(mentionBeside, token, name)
			return ok
		}
	}
	for _, other := range []struct {
		fault       mentionFault
		name, shown string
	}{
		{mentionBackslash, slashed, token.path},
		{mentionEscapedSpace, token.spaced, token.spaced},
		{mentionTrailing, string(leadingPath([]byte(name))), token.path},
	} {
		if other.name == name {
			continue
		}
		if isFile, ok := r.isThere(other.name); isFile || !ok {
			r.note(other.fault, token, other.shown)
			return ok
		}
	}
	if isDrivePath(slashed) {
		r.noteOutside(token, slashed, EdgeAbsolute)
		return true
	}
	if token.spaced != "" {
		return r.readUnnamed(token, token.spaced, token.spaced)
	}
	return r.readUnnamed(token, slashed, token.path)
}
