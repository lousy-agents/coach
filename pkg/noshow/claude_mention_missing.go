package noshow

import "strings"

// isThere reports whether name names a file from the root.
func (r *mentionReader) isThere(name string) (isFile, ok bool) {
	if name == "" {
		return false, true
	}
	target, ok := r.find(name, len(name) > maxImportTargetBytes)
	return ok && target.status == EdgeOK, ok
}

// readMissing notes why no file has the name of token, which stands in the text itself: first where it is a file that
// Claude Code misses, and then a name that no file has.
func (r *mentionReader) readMissing(token mentionToken, name string) bool {
	slashed := strings.ReplaceAll(name, `\`, "/")
	for _, read := range []func() (found, ok bool){
		func() (bool, bool) { return r.readBeside(token, name) },
		func() (bool, bool) { return r.readAs(mentionBackslash, token, slashed, token.path) },
		func() (bool, bool) { return r.readAs(mentionEscapedSpace, token, token.spaced, token.spaced) },
		func() (bool, bool) { return r.readTrailing(token, name) },
		func() (bool, bool) { return r.readSpaced(token) },
	} {
		if found, ok := read(); found || !ok {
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

// readAs notes fault where name, another way to read the path of token, is that of a file.
func (r *mentionReader) readAs(fault mentionFault, token mentionToken, name, shown string) (found, ok bool) {
	isFile, ok := r.isThere(name)
	if isFile {
		r.note(fault, token, shown)
	}
	return isFile, ok
}
