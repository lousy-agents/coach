package doctor

import "io/fs"

// specialFile records a named pipe, socket, device or other irregular file the walk met at path, or a link at path
// that leads to one. The walk never opens it: no harness loads one, and opening a pipe can block. At an agent file's
// path a check is left undecided, so it is unreadable there; anywhere else it is only reported (DR-8).
func (w *walker) specialFile(path string, mode fs.FileMode) {
	if w.spec.isAgentFile(path) {
		w.notice(NoticeUnreadableFile, path, reasonDetail(ReasonNotRegular))
		return
	}
	w.notice(NoticeSpecialFile, path, reasonDetail(specialFileKind(mode)))
}

// specialFileKind names what a mode holds, from its type bits only.
func specialFileKind(mode fs.FileMode) NoticeReason {
	switch {
	case mode&fs.ModeNamedPipe != 0:
		return ReasonNamedPipe
	case mode&fs.ModeSocket != 0:
		return ReasonSocket
	case mode&fs.ModeDevice != 0:
		return ReasonDevice
	}
	return ReasonIrregular
}
