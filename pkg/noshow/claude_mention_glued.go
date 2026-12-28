package noshow

// readGlued notes a mention that Claude Code does not read, where its path or a shorter one is that of a file.
func (r *mentionReader) readGlued(token mentionToken) bool {
	if found, ok := r.readGluedPath(token); found || !ok || token.isQuoted {
		return ok
	}
	for _, path := range shorterPaths(token.path) {
		token.path, token.end = path, token.start+1+len(path)
		if found, ok := r.readGluedPath(token); found || !ok {
			return ok
		}
	}
	return true
}

func (r *mentionReader) readGluedPath(token mentionToken) (found, ok bool) {
	name, isKnown := r.nameOf(token)
	if !isKnown {
		return false, true
	}
	target, ok := r.find(name, token.tooLong)
	if !ok || target.status != EdgeOK {
		return false, ok
	}
	if !r.isHidden(token) {
		r.note(mentionGlued, token, token.path)
	}
	return true, true
}
