package doctor

import (
	"io/fs"
	"maps"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor/internal/overlay"
)

// Overlay returns base as it would be once pending edits are made: each path in contents holds those bytes, and each path
// in deleted is not there. Pass it as Input.FS to check an edit before it is written; the report's inputs.overlay is then
// true, unless you wrap what Overlay returns. It writes nothing, reads base only when it is read itself, and copies the map
// and the list but not the bytes, which must not change afterwards. It is safe for concurrent use when base is.
//
// Every path is relative to the root, as in Input.Paths. A path in both contents and deleted is a new file, the folders
// that a new file needs are there too, and deleting a folder deletes all it holds. Where base implements fs.ReadLinkFS, an
// edit goes through a symbolic link to the file it leads to, as an editor's does, so every path to that file shows it; one
// through a link that leads out of the root changes nothing. Deleting a link leaves the file it leads to.
//
// Overlay returns an error that wraps ErrInvalidInput, and names the path, for one that is not in the form fs.ValidPath asks
// for, or is ".", and for content at a path and below it. An edit that base has no place for, because a folder is there, a
// file is above it or a link gives one file the content of two edits that differ, is found only when the overlay is read: that path then fails with fs.ErrInvalid, and Run refuses the
// Input with ErrInvalidInput.
//
// Put all pending edits into one Overlay: each one laid over another looks at every path again, so a pile of them is slow.
//
// What it returns implements fs.ReadLinkFS, fs.StatFS and fs.ReadDirFS where base does.
func Overlay(base fs.FS, contents map[string][]byte, deleted []string) (fs.FS, error) {
	if base == nil {
		return nil, errNilFS
	}
	names := slices.Sorted(maps.Keys(contents))
	for _, name := range slices.Concat(names, deleted) {
		if name == "." || !fs.ValidPath(name) {
			return nil, errOverlayPath(name)
		}
	}
	for _, name := range names {
		if isBelowFile(name, contents) {
			return nil, errOverlayBelowFile(name)
		}
	}
	return overlay.New(base, contents, deleted, maxLinkHops), nil
}

func isBelowFile(name string, contents map[string][]byte) bool {
	for above := folderOf(name); above != "."; above = folderOf(above) {
		if _, isFile := contents[above]; isFile {
			return true
		}
	}
	return false
}
