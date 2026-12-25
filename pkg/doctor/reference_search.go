package doctor

import (
	"path"
	"strings"
)

// referenceTarget is a reading with what the run needs to know of it before it looks for it, worked out once however
// many folders it is looked for from (review round 3, R3-M1).
type referenceTarget struct {
	referenceReading
	// rises is how many folders the path climbs above the one it starts in.
	rises int
	// elsewhere marks an absolute or ~/ path.
	elsewhere bool
	// unnameable marks a path too long or too deep to name a file, and tooLongName one that holds such a name.
	unnameable, tooLongName bool
}

func newReferenceTarget(reading referenceReading) referenceTarget {
	clean := path.Clean(reading.path)
	rises := 0
	for clean == ".." || strings.HasPrefix(clean, "../") {
		rises++
		clean = strings.TrimPrefix(clean[len(".."):], "/")
	}
	return referenceTarget{
		referenceReading: reading,
		rises:            rises,
		elsewhere:        isAbsoluteOrHome(reading.path),
		unnameable:       len(reading.path) > maxImportTargetBytes || strings.Count(clean, "/") > maxLinkTargetDepth,
		tooLongName:      hasTooLongName(reading.path),
	}
}

// leavesFrom reports a relative target that leads out of the tree from the folder at dir.
func (t referenceTarget) leavesFrom(dir string) bool {
	return t.rises > 0 && (dir == "." || t.rises > strings.Count(dir, "/")+1)
}

// missingPath is a path one reading named with nothing there, and plain says which reading it was (referenceReading).
type missingPath struct {
	at    string
	plain bool
}

// referenceSearch is the search for what one reference names from one folder.
type referenceSearch struct {
	w      *walker
	folder referenceFolder
	// found is set once a reading names something, or leads where the library does not look, or the run must stop.
	found bool
	// missing holds each path a reading named with nothing there.
	missing []missingPath
	// failure is the notice of the first reading the run could not look at.
	failure Notice
}

// searchFrom looks for each of targets from folder, the likeliest first, until one is found.
func (w *walker) searchFrom(folder referenceFolder, targets []referenceTarget) referenceSearch {
	search := referenceSearch{w: w, folder: folder}
	for _, target := range targets {
		if search.lookFor(target); search.found {
			break
		}
	}
	return search
}

// lookFor looks for target: resolved as the kernel resolves a path, and, when that finds nothing, with its .. segments
// dropped as text, as a browser reads a link (consensus panel round 18, Q4). It asks nothing about one that can name no
// file, and counts the bytes of any other as work.
func (s *referenceSearch) lookFor(target referenceTarget) {
	if s.found = target.leavesFrom(s.folder.path); s.found || target.unnameable {
		return
	}
	if s.found = !s.w.chargeRead(len(target.path)); s.found {
		return
	}
	clean := path.Join(s.folder.path, target.path)
	s.addMissing(clean, target)
	if target.tooLongName {
		return
	}
	s.resolve(s.folder.real, target.path, target)
	if !s.found && strings.Contains(target.path, "..") {
		s.resolve(".", clean, target)
	}
}

// resolve looks for text, a form of target, from dir.
func (s *referenceSearch) resolve(dir, text string, target referenceTarget) {
	at, ok := s.w.resolveImportTarget(dir, text)
	switch {
	case !ok:
		s.found = true
	case at.status == EdgeMissingTarget || at.nameTooLong:
		s.addMissing(at.missing, target)
	case at.status != EdgeUnreadable:
		s.found = true
	case s.failure.Code == "":
		s.failure = at.failure
	}
}

// addMissing adds at, but not twice in a row, as when no link stands between a path as written and the real one.
func (s *referenceSearch) addMissing(at string, target referenceTarget) {
	missing := missingPath{at: at, plain: target.plain}
	if last := len(s.missing) - 1; at != "" && (last < 0 || s.missing[last] != missing) {
		s.missing = append(s.missing, missing)
	}
}
