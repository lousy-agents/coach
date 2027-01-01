package main

import (
	"io/fs"
	"strconv"
	"strings"
)

// ignoredList is git's ignored files and folders, as a noshow.IgnoreMatcher.
type ignoredList struct{ files, folders map[string]bool }

// newIgnoredList reads entries as `git ls-files -z --others --ignored --exclude-standard --directory` prints them:
// paths from the root, a folder's ending in "/".
func newIgnoredList(entries []string) (ignoredList, *failure) {
	list := ignoredList{files: map[string]bool{}, folders: map[string]bool{}}
	for i, entry := range entries {
		if entry == "./" {
			return ignoredList{}, refusedIgnoredRoot()
		}
		path, isFolder := strings.CutSuffix(entry, "/")
		if !fs.ValidPath(path) || path == "." || strings.ContainsRune(path, 0) {
			return ignoredList{}, refused("ignored[" + strconv.Itoa(i) + "] " + strconv.Quote(entry) + " is not a path below the root")
		}
		if isFolder {
			list.folders[path] = true
		} else {
			list.files[path] = true
		}
	}
	return list, nil
}

// Ignored reports a listed file or folder, and everything below a listed folder.
func (l ignoredList) Ignored(path string, isDir bool) bool {
	if isDir && l.folders[path] || !isDir && l.files[path] {
		return true
	}
	for end := strings.LastIndexByte(path, '/'); end > 0; end = strings.LastIndexByte(path, '/') {
		path = path[:end]
		if l.folders[path] {
			return true
		}
	}
	return false
}
