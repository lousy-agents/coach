package doctor

import (
	"io/fs"
	"slices"
)

// entryShape is what an ignore decision needs to know of an entry: a folder is matched as one, while a link is matched
// as a file whatever it leads to, as git's lstat has it; and only an entry that is not a file can hold agent files.
type entryShape int8

const (
	shapeFile entryShape = iota
	shapeFolder
	shapeLink
)

func shapeOfMode(mode fs.FileMode) entryShape {
	switch {
	case mode.IsDir():
		return shapeFolder
	case mode&fs.ModeSymlink != 0:
		return shapeLink
	}
	return shapeFile
}

// shapeOfEntry is the shape of an entry a copy meets: a link stays a link whatever it resolves to, as the walk sees it.
func shapeOfEntry(e orderedEntry) entryShape {
	if e.link {
		return shapeLink
	}
	return shapeOfKind(e.kind)
}

func shapeOfKind(kind entryKind) entryShape {
	switch kind {
	case entrySubdir:
		return shapeFolder
	case entryFile, entrySpecial:
		return shapeFile
	}
	return shapeLink
}

// mayHoldAgentFiles reports whether an entry the run does not read could be, or hold, what a harness loads: an agent
// file, an entry at or above an agent location, or a folder or link below a directory-prefix location, which can hold
// agent files at any depth though its own name lacks the location's suffix, as .github/instructions/local/ does. An
// ignored one gets an ignored-agent-file notice (review round 1, M1), and a dangling link that is one leaves the run
// incomplete (consensus panel Q9; review round 2).
func (s specData) mayHoldAgentFiles(path string, shape entryShape) bool {
	if s.isAgentPathOrAbove(path) {
		return true
	}
	return shape != shapeFile && slices.ContainsFunc(s.Catalog.Locations, func(location catalogLocation) bool {
		return location.Match == matchDirectoryPrefix && isBelow(path, location.Path)
	})
}
