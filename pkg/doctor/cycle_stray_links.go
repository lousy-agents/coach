package doctor

import (
	"slices"
	"strings"
)

// strayLinks returns the notices of the links that lead to nothing, and of those out of the repository that do not leave the
// run incomplete where they lie.
func (w *walker) strayLinks() []Notice {
	strays := []Notice{}
	for _, given := range w.notices {
		isOutside := given.Code == NoticeSymlinkOutsideRoot && (!given.Incomplete || w.isExcludedLink(given))
		if w.tick() && (isOutside || isDeadLink(given)) {
			strays = append(strays, given)
		}
	}
	slices.SortStableFunc(strays, func(a, b Notice) int { return strings.Compare(a.Path, b.Path) })
	return strays
}

func isDeadLink(given Notice) bool {
	return (given.Code == NoticeSymlinkDangling || given.Code == NoticeSymlinkUnresolved) && isDangling(given.Detail.Reason)
}

// straysBelow returns the stray links below the real folder.
func (c *linksInCycles) straysBelow(real string) []Notice {
	return partBelow(c.strays, real, func(given Notice) string { return given.Path })
}
