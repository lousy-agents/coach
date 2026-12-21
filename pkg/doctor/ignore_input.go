package doctor

// Names of the ignore sources a report's inputs.ignore_sources lists, in git's order of precedence.
const (
	ignoreSourceGitignoreFiles = "gitignore_files"
	ignoreSourceInfoExclude    = "info_exclude"
	ignoreSourceGlobalExcludes = "global_excludes"
	ignoreSourceCallerMatcher  = "matcher"
)

// excludeGiven reports exclude content the caller passed: nil is not given, and any other slice, an empty one
// included, is (consensus panel round 8, Q19 point 4, a 2-1 decision for the maintainer to confirm). os.ReadFile
// returns a non-nil empty slice for an empty file and nil for a missing one, so a caller that reads the file passes
// exactly what exists.
func excludeGiven(content []byte) bool { return content != nil }

// ignoreSettingsConflict reports settings that contradict each other: Disable with anything else, or a caller's
// matcher with exclude content, which only the built-in matcher reads.
func ignoreSettingsConflict(in IgnoreInput) bool {
	excludes := excludeGiven(in.InfoExclude) || excludeGiven(in.GlobalExcludes)
	return (in.Disable && (in.Matcher != nil || excludes)) || (in.Matcher != nil && excludes)
}

// ignoreSources names the ignore sources a run applies.
func ignoreSources(in IgnoreInput) []string {
	switch {
	case in.Disable:
		return []string{}
	case in.Matcher != nil:
		return []string{ignoreSourceCallerMatcher}
	}
	sources := []string{ignoreSourceGitignoreFiles}
	if excludeGiven(in.InfoExclude) {
		sources = append(sources, ignoreSourceInfoExclude)
	}
	if excludeGiven(in.GlobalExcludes) {
		sources = append(sources, ignoreSourceGlobalExcludes)
	}
	return sources
}
