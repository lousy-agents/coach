package doctor

import "slices"

// noteDeadIn notes the path below link of a link that leads to nothing, when an agent would load what is there by its name,
// or takes any name there for one of its own.
func (c *linksInCycles) noteDeadIn(places []placeBelow, link, from, met string) {
	at := link + "/" + from
	decides := slices.IndexFunc(places, func(place placeBelow) bool { return place.takesIn(from) && c.holds(*place.linkPlace, at) })
	if decides >= 0 && places[decides].isLost() {
		c.noteDead(c.realPathOf(met), at)
	}
}

// realPathOf returns the path at which the link that the walk met at path is read.
func (w *walker) realPathOf(path string) string {
	folder, ok := w.resolveImportTarget(".", "./"+folderOf(path))
	if !ok || folder.real == "" {
		return path
	}
	return joinRepoPath(folder.real, baseName(path))
}

// noteOutsideIn reports a link out of the repository by its path below link, when an agent would load what is there by its
// name, or a file below it if it is a folder, which its name does not rule out.
func (c *linksInCycles) noteOutsideIn(places []placeBelow, link, from string, reason NoticeReason) {
	at := link + "/" + from
	mayBeFolder := !hasTextExtension([]byte(from))
	for _, place := range places {
		isHere := place.takesIn(from)
		if !isHere && !(mayBeFolder && place.isNamed() && place.goesBelow(from)) || !c.holds(*place.linkPlace, at) {
			continue
		}
		if (!isHere || place.isNamed()) && !c.hasNotice(NoticeSymlinkOutsideRoot, at) {
			c.outsideLink(at, reason)
		}
		return
	}
}
