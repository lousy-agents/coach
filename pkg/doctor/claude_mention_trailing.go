package doctor

// readTrailing notes a mention with text right after the path of a file, such as docs/x.md:12.
func (r *mentionReader) readTrailing(token mentionToken, name string) (found, ok bool) {
	for _, path := range leadingPaths(name) {
		if path == name {
			continue
		}
		switch isFile, ok := r.isThere(path); {
		case !ok:
			return false, false
		case isFile && r.isHidden(token):
			return true, true
		case isFile:
			r.note(mentionTrailing, token, token.path)
			return true, true
		}
	}
	return false, true
}

// meaningWithoutTrailing returns the longest start of name that means a file, as docs/x.md does in docs/x.md:12.
func meaningWithoutTrailing(name string) (string, missingMeans) {
	for _, path := range leadingPaths(name) {
		if meaning := meaningOfMention(path); meaning != meansNothing {
			return path, meaning
		}
	}
	return "", meansNothing
}

// leadingPaths returns the starts of name that may be the path that the text means, the longest first.
func leadingPaths(name string) []string {
	longest := string(leadingPath([]byte(name)))
	return append([]string{longest}, shorterPaths(longest)...)
}
