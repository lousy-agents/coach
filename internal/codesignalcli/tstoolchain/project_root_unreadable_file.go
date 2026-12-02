package tstoolchain

// absorbUnreadableFile keeps the first path that names a file outside the repository root, for the kind of file that
// could not be read: a root's own file needs no path, and any file named is one that could not be read. It keeps the first
// refusal too.
func (s *projectRootSummary) absorbUnreadableFile(outcome projectRootOutcome) {
	if outcome.manifestUnreadable && s.manifestFile == "" {
		s.manifestFile = outcome.unreadableFile
	}
	if outcome.installedUnreadable && s.installedFile == "" {
		s.installedFile = outcome.unreadableFile
	}
	if !s.refusal.found() {
		s.refusal = outcome.refusal
	}
	if outcome.refusal.found() {
		s.refusals = append(s.refusals, ProjectRefusal{Path: outcome.refusal.path, Cause: outcome.refusal.cause})
	}
}
