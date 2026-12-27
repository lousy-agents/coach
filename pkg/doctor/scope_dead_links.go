package doctor

import "path"

// noteScopeDead notes the link at path, read at real, when it leads to nothing.
func (w *walker) noteScopeDead(path, real string, reason NoticeReason) {
	if isDangling(reason) {
		w.scope.dead[path] = real
	}
}

// nameDeadLink names the link that leads to nothing at path, or at a folder above it, so that the run gives its finding. Files
// that the run did not read may name what is not there either.
func (w *walker) nameDeadLink(path string) {
	for at := path; at != "."; at = folderOf(at) {
		real, isDead := w.scope.dead[at]
		if !isDead {
			continue
		}
		w.scope.missing, w.scope.namedDead = true, true
		w.scope.named[at] = true
		for _, other := range append(w.placesInLinkedFolders(real), real) {
			w.nameDeadAt(other, real)
		}
		return
	}
}

// nameDeadAt also names the link read at real at path, where a full run may give its finding.
func (w *walker) nameDeadAt(path, real string) {
	if !w.spec.reportsLinkAt(path) || !w.isReadAt(path, real) {
		return
	}
	if !w.scope.looked[path] {
		w.lookFor(path)
	}
	w.scope.named[path] = true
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
	if s == nil {
		return true
	}
	for _, at := range link.paths {
		if s.named[at.path] {
			return true
		}
	}
	return false
}
