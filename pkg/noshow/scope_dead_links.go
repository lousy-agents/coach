package noshow

import "path"

// nameLostLink names the link at path, or at a folder above it, that leads to no file of the repository, so that the run
// says of it what a full run does. Files that the run did not read may name what is not there either.
func (w *walker) nameLostLink(path string) {
	for at := path; at != "."; at = folderOf(at) {
		link, isLost := w.scope.lost[at]
		if !isLost {
			continue
		}
		w.scope.missing, w.scope.namedLost = w.scope.missing || link.isDead, true
		w.scope.named[at] = w.scope.named[at] || link.isDead
		for _, other := range append(w.placesInLinkedFolders(link.real), link.real) {
			w.nameLostAt(other, link)
		}
		return
	}
}

// nameLostAt also looks at path for link, where a full run may say something of it.
func (w *walker) nameLostAt(path string, link lostLink) {
	if !w.spec.reportsLinkAt(path) || !w.isReadAt(path, link.real) {
		return
	}
	if !w.scope.looked[path] {
		w.lookFor(path)
	}
	w.scope.named[path] = w.scope.named[path] || link.isDead
}

// isReadAt reports whether the links above path lead to the entry real.
func (w *walker) isReadAt(name, real string) bool {
	if name == real {
		return true
	}
	folder, ok := w.lookBehind(folderOf(name))
	return ok && path.Join(folder.real, baseName(name)) == real
}

// coversLink reports a link that the run was asked about: any in a full run.
func (s *runScope) coversLink(link danglingLink) bool {
	if s == nil || s.lostBehind[link.real] {
		return true
	}
	for _, at := range link.paths {
		if s.named[at.path] {
			return true
		}
	}
	return false
}
