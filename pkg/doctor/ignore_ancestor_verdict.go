package doctor

import (
	"context"
	"io/fs"
)

// ancestorVerdict is what ancestor-only loading decided about one path.
type ancestorVerdict struct {
	ignored bool
	// known is false when the walk would not have reached a verdict the run could stand on: a folder above path could
	// not be entered or read, a .gitignore above it could not be read, or the run stopped. notices says why where the
	// walk would have reported it.
	known   bool
	notices []Notice
}

// ancestorIgnored decides path reading only the .gitignore files of the folders above it, as a scoped run does (DR-21,
// Task 12), under the run's own limits. It decides as the walk does at the same path: a folder above that is ignored
// excludes everything below it, a link above is matched as a file and then followed to its folder, whose own
// .gitignore applies at the link's path (consensus panel round 8, Q19 points 1 and 6). On an FS that can tell links
// apart it lists no folder; on one that cannot, it takes each type from the parent's listing, as the walk does
// (review round 1, M3).
func ancestorIgnored(ctx context.Context, fsys fs.FS, in IgnoreInput, limits Limits, path string, isDir bool) ancestorVerdict {
	spec := mustBuiltinSpec()
	w := newWalker(ctx, fsys, appliedLimits(limits, spec.Limits.Defaults), spec)
	w.ignore = newIgnoreState(in, w.step)
	ignored, ok := w.ancestorIgnored(path, isDir)
	complete := ok && !w.stopped && !hasIncompleteNotice(w.notices)
	return ancestorVerdict{ignored: ignored, known: complete, notices: w.notices}
}

func hasIncompleteNotice(notices []Notice) bool {
	for _, n := range notices {
		if n.Incomplete {
			return true
		}
	}
	return false
}
