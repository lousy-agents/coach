package doctor

func (w *walker) name(path string, entry scopeEntry) {
	w.scope.named[path], w.scope.reals[entry.real] = true, true
	w.keepLooked(path, entry)
}

func (w *walker) keepLooked(path string, entry scopeEntry) {
	if entry.ignored {
		w.ignoredLoads.files = append(w.ignoredLoads.files, walkedFile{path: path, real: entry.real})
		return
	}
	w.admit(path, entry.real)
}

// lookBehind returns what path leads to, and says so in a notice when it could not be looked at.
func (w *walker) lookBehind(path string) (importTarget, bool) {
	target, ok := w.resolveImportTarget(".", path)
	if ok && target.status == EdgeUnreadable && !w.walkNoticed(target.failure) {
		w.notices = append(w.notices, target.failure)
	}
	return target, ok
}

// nameBehind also names the file that a link on the way to path leads to, when it is an agent file at its own path, since a
// full run reports what is wrong with one file at the first path that leads to it.
func (w *walker) nameBehind(path, real string) {
	if real == "" {
		target, ok := w.lookBehind(path)
		if !ok || target.status != EdgeOK {
			return
		}
		real = target.real
	}
	if real == path || w.scope.looked[real] || w.scope.asked[real] || !w.spec.isAgentFile(real) {
		return
	}
	if entry := w.lookFor(real); entry.state == lookedFile {
		w.name(real, entry)
	}
}
