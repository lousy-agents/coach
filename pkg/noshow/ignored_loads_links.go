package noshow

import "slices"

// lookAtIgnoredLink follows a link to where the agent that loads it goes. One that cannot be followed is reported as the
// walk reports it.
func (w *walker) lookAtIgnoredLink(entry ignoredEntry) {
	target, ok := w.resolve(entry.real)
	switch {
	case !ok:
	case target.outside != "":
		w.outsideLink(entry.path, target.outside)
	case target.reason != "":
		w.unresolvedLink(entry.path, entry.real, target.reason)
	case target.mode.IsDir():
		w.followIgnoredLink(entry, target.real)
	default:
		w.keepIgnoredFile(entry, target.real, target.mode)
	}
}

// followIgnoredLink goes on below a link to a folder where an agent looks for files. Like a copy, it counts the link
// against max_link_copies and takes one to a folder it is inside for a cycle, as it does one, met at its own path, to a
// folder above that.
func (w *walker) followIgnoredLink(entry ignoredEntry, target string) {
	if !holdsFilesLoadedByName(entry.path) || w.skipped(entry.in.dir.path, baseName(entry.path)) {
		return
	}
	if target == "." || slices.Contains(entry.in.chain, target) || !entry.in.linked && onChain(entry.in.chain, target) {
		w.copiedCycle(entry.real, entry.path, entry.path)
		return
	}
	if !w.copyLimitReached(entry.path) {
		w.lookBelowIgnored(entry, target, true)
	}
}
