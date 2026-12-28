package doctor

// sharedHarness owns a path two or more harnesses claim.
const sharedHarness = "shared"

// harnessOf returns the harness a file belongs to, as docs/doctor/spec.md ("Which harness a file belongs to")
// decides it, or "" for none.
func (s specData) harnessOf(file string) string {
	if !s.claimable.mayClaim(file) {
		return ""
	}
	return s.claimedBy(file)
}

func (s specData) claimedBy(file string) string {
	if s.isAdditionalClaudeMemoryFile(file) {
		return "claude"
	}
	owner := soleOwner(s.claimingHarnesses(file))
	if owner == "" {
		owner = soleOwner(s.nestedNameHarnesses(file))
	}
	if s.excludedBySuffix(file) {
		return ""
	}
	return owner
}

func soleOwner(harnesses []string) string {
	switch len(harnesses) {
	case 0:
		return ""
	case 1:
		return harnesses[0]
	}
	return sharedHarness
}

// excludedBySuffix reports a file below a suffix-restricted directory that lacks the suffix, belongs to no location
// and is not a nested instruction name: the harness that owns the directory does not load it.
func (s specData) excludedBySuffix(file string) bool {
	if s.isNestedName(baseName(file)) || s.inLocation(file) {
		return false
	}
	return s.belowSuffixRestrictedDirectory(file)
}
