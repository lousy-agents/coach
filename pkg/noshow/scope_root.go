package noshow

import "io/fs"

// hasRoot looks at the root, so that no path reads as missing where the whole repository is. As in the walk, an FS that
// calls its own root invalid cannot be run.
func (w *walker) hasRoot() bool {
	var fact pathFact
	if !w.fsCall(func() { fact = w.rootFact() }) {
		return false
	}
	switch fact.reason {
	case "":
		return true
	case ReasonInvalid:
		w.end(errRootInvalid)
	default:
		w.notice(NoticeUnreadableDirectory, ".", reasonDetail(fact.reason))
	}
	return false
}

func (w *walker) rootFact() pathFact {
	if w.links != nil {
		return lstatFact(w.links, ".")
	}
	if _, err := fs.Stat(w.fsys, "."); err != nil {
		return pathFact{reason: fileErrorReason(err)}
	}
	return pathFact{}
}
