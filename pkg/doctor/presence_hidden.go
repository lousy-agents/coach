package doctor

import (
	"slices"
	"strings"
)

// mayHide reports whether a file the rule looks for may be where the walk could not look (consensus panel round 25, Q1).
func (w *walker) mayHide(args fileExistsArgs) bool {
	return w.walkEnded || slices.ContainsFunc(w.notices[:w.walkNotices], func(given Notice) bool {
		return given.Incomplete && hidesPresence(given, args)
	})
}

// hidesPresence reports whether what the notice of the walk is about may be, or hold, a file the rule looks for. A limit
// can leave out any file of the tree.
func hidesPresence(given Notice, args fileExistsArgs) bool {
	at, isFolder := hiddenPlace(given)
	return given.Code == NoticeLimitReached || at == "." || slices.ContainsFunc(args.Paths, func(want string) bool {
		folder, isBelowIt := strings.CutSuffix(want, "/")
		switch {
		case folder == at, isBelowIt && isBelow(at, folder), isBelow(folder, at):
			return true
		}
		return args.MatchBasename && (isFolder || baseName(at) == want)
	})
}

// hiddenPlace returns the path that the walk could not look at, and whether it is a folder or may be one. A .gitignore
// decides about every file below its folder. A link whose name has the extension of a text file is taken for a file.
func hiddenPlace(given Notice) (path string, isFolder bool) {
	switch {
	case baseName(given.Path) == ".gitignore":
		return folderOf(given.Path), true
	case given.Code == NoticeUnreadableFile:
		return given.Path, false
	}
	return given.Path, given.Code == NoticeUnreadableDirectory || !hasTextExtension([]byte(given.Path))
}
