package doctor

// validateInput refuses an Input the run cannot honor, because a report that silently ignored Paths would read as a
// clean result for work that never ran, and ignore settings that contradict each other leave no way to tell which the
// caller meant. It returns the custom rules with the ids it validated.
func validateInput(in Input) ([]customRule, error) {
	if in.FS == nil {
		return nil, errNilFS
	}
	rules, err := validateRules(in.Rules)
	switch {
	case err != nil:
		return nil, err
	case len(in.Paths) > 0:
		return nil, errScopedRun
	case ignoreSettingsConflict(in.Ignore):
		return nil, errIgnoreSettings
	}
	return rules, validateLimits(in.Limits)
}
