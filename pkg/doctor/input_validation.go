package doctor

// validateInput refuses an Input the run cannot honor, because a report that silently left out a custom rule,
// ignored Paths or skipped the caller's ignore settings would read as a clean result for work that never ran.
func validateInput(in Input) error {
	switch {
	case in.FS == nil:
		return errNilFS
	case len(in.Rules) > 0:
		return errCustomRules
	case len(in.Paths) > 0:
		return errScopedRun
	case ignoreRequested(in.Ignore):
		return errIgnoreSettings
	}
	return validateLimits(in.Limits)
}

func ignoreRequested(ignore IgnoreInput) bool {
	return ignore.Disable || ignore.Matcher != nil || len(ignore.InfoExclude) > 0 || len(ignore.GlobalExcludes) > 0
}
