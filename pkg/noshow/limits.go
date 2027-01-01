package noshow

func validateLimits(limits Limits) error {
	if limits.MaxDepth < 0 || limits.MaxEntries < 0 || limits.MaxLinkCopies < 0 || limits.MaxFileBytes < 0 || limits.MaxEdges < 0 ||
		limits.MaxIgnoreBytes < 0 || limits.MaxIgnoreSteps < 0 || limits.MaxApplyToBytes < 0 || limits.MaxRulePathsBytes < 0 || limits.MaxRelatedLocations < 0 ||
		limits.MaxFindingsPerRule < 0 || limits.MaxReferences < 0 {
		return errNegativeLimit
	}
	return nil
}

// appliedLimits replaces each zero field with its default, so a report states the same limits whether the caller
// left a field zero or spelled the default out (DR-3).
func appliedLimits(limits, defaults Limits) Limits {
	return Limits{
		MaxDepth:            orDefault(limits.MaxDepth, defaults.MaxDepth),
		MaxEntries:          orDefault(limits.MaxEntries, defaults.MaxEntries),
		MaxLinkCopies:       orDefault(limits.MaxLinkCopies, defaults.MaxLinkCopies),
		MaxFileBytes:        orDefault(limits.MaxFileBytes, defaults.MaxFileBytes),
		MaxEdges:            orDefault(limits.MaxEdges, defaults.MaxEdges),
		MaxIgnoreBytes:      orDefault(limits.MaxIgnoreBytes, defaults.MaxIgnoreBytes),
		MaxIgnoreSteps:      orDefault(limits.MaxIgnoreSteps, defaults.MaxIgnoreSteps),
		MaxApplyToBytes:     orDefault(limits.MaxApplyToBytes, defaults.MaxApplyToBytes),
		MaxRulePathsBytes:   orDefault(limits.MaxRulePathsBytes, defaults.MaxRulePathsBytes),
		MaxRelatedLocations: orDefault(limits.MaxRelatedLocations, defaults.MaxRelatedLocations),
		MaxFindingsPerRule:  orDefault(limits.MaxFindingsPerRule, defaults.MaxFindingsPerRule),
		MaxReferences:       orDefault(limits.MaxReferences, defaults.MaxReferences),
	}
}

func orDefault[T int | int64](value, fallback T) T {
	if value == 0 {
		return fallback
	}
	return value
}
