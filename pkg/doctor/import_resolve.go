package doctor

import (
	"io/fs"
	"strings"
)

// importTarget is where an import's path leads: an EdgeStatus, and for a target inside the tree its real path, with
// no symbolic link in it, and its type.
type importTarget struct {
	status EdgeStatus
	real   string
	mode   fs.FileMode
	// outside says how a target outside the tree leaves it.
	outside NoticeReason
	// failure is the notice an unreadable target gets where its lookup failed, so the run is incomplete: what is
	// there, and its own imports, went unchecked (review round 1, M1).
	failure Notice
	// missing is where a missing target would be: the real path of the last folder along it, and the names below that. It
	// is empty when a name along the way is no file name, or lies below a file.
	missing string
	// nameTooLong marks an unreadable target that an FS refused because of a name's length; missing is set for it too.
	nameTooLong bool
	// links are the real paths of the symbolic links along the way, in the order they were followed.
	links []string
}

// resolveImportTarget resolves target, an import's unescaped path, from dir, the real folder of the file that holds
// it, as Claude Code resolves it: a home or absolute path, a Windows drive path among them, is outside the tree and
// never looked at, on every OS (DR-3, DR-7, AC-5.3), and a NUL byte, which no file name holds, makes it missing; any
// other is resolved one segment at a time, as the kernel resolves it, through the walk's own link resolution, so a
// link along the way is followed and one that leads out of the tree is never followed out of it (docs/doctor/spec.md,
// "Imports"). It returns false when the run must stop.
func (w *walker) resolveImportTarget(dir, target string) (importTarget, bool) {
	switch {
	case target == "~" || strings.HasPrefix(target, "~/"):
		return importTarget{status: EdgeHome}, true
	case strings.HasPrefix(target, "/"), isDrivePath(target):
		return importTarget{status: EdgeAbsolute}, true
	case strings.IndexByte(target, 0) >= 0:
		return importTarget{status: EdgeMissingTarget}, true
	}
	r := linkResolution{w: w, at: w.paths.folder(dir), mode: fs.ModeDir, text: textCursor{text: target}, budget: maxLinkTextBytes, forImport: true}
	for !r.done {
		segment, more := r.next()
		if !more {
			return w.classifyResolved(w.paths.nodes[r.at].path, r.mode), true
		}
		r.step(segment)
	}
	if r.stopped {
		return importTarget{}, false
	}
	found := importTargetOf(r.answer, r.hops > 0)
	found.links = r.followed
	switch {
	case r.failed == "":
	case found.status == EdgeUnreadable:
		found.failure = newNotice(r.failedCode, r.failed, reasonDetail(r.answer.reason))
		if r.nameTooLong {
			found.nameTooLong, found.missing = true, r.missingPath()
		}
	case r.answer.reason == ReasonNotExist:
		found.missing = r.missingPath()
	}
	return found, true
}

// importTargetOf gives the status of a resolution that ended before its last segment: outside the tree, by its own ..
// segments or by a link's text, or at a reason.
func importTargetOf(answer linkTarget, followedLink bool) importTarget {
	switch {
	case answer.outside != "" && followedLink:
		return importTarget{status: EdgeSymlinkOutside, outside: answer.outside}
	case answer.outside != "":
		return importTarget{status: EdgePathTraversal, outside: answer.outside}
	case answer.reason == ReasonNotExist || answer.reason == ReasonLoop:
		return importTarget{status: EdgeMissingTarget}
	}
	return importTarget{status: EdgeUnreadable}
}

// classifyResolved gives the status of a resolution that reached real, a path with no link in it, of type mode. A
// regular file is EdgeOK until it is read.
func (w *walker) classifyResolved(real string, mode fs.FileMode) importTarget {
	if mode.Type() == 0 {
		return importTarget{status: EdgeOK, real: real, mode: mode}
	}
	return importTarget{status: EdgeNotRegular, real: real, mode: mode}
}

// isDrivePath reports a Windows absolute path written with a forward slash, such as C:/Users/me/notes.md, which
// Claude Code's memory page gives as the way to import one on Windows (review round 1, M5). C:\notes.md is a relative
// name, as any backslash is (DR-4).
func isDrivePath(target string) bool {
	return len(target) >= 3 && target[1] == ':' && target[2] == '/' &&
		('a' <= target[0] && target[0] <= 'z' || 'A' <= target[0] && target[0] <= 'Z')
}

// withoutDrive returns path without the drive letter and colon that a Windows path with backslashes starts with.
func withoutDrive(path []byte) []byte {
	if len(path) >= 3 && isASCIILetter(path[0]) && path[1] == ':' && path[2] == '\\' {
		return path[2:]
	}
	return path
}
