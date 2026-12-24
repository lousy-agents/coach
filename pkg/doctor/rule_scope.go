package doctor

import "slices"

// rulesSkippedInScope lists, in byte order, the ids of the custom rules a scoped run does not run: each whose
// FileLocal is missing or returns false (AC-11.8). It takes the rules validateInput returned, so a run asks each rule
// its id once (review round 1, L2). Task 12 puts them in scope.rules_skipped, and there treats a rule whose FileLocal
// panics as not run: listed in rules_skipped, with a rule_panicked check-failed notice (consensus panel round 16, Q4).
// Until then a panic refuses the rules (review round 2, L6). The rules are in Input.Rules order, so each one's index is
// its index there.
func rulesSkippedInScope(rules []customRule) ([]string, error) {
	skipped := []string{}
	for index, rule := range rules {
		local, returned := isFileLocal(rule.rule)
		if !returned {
			return nil, errRulePanicked(index, "FileLocal")
		}
		if !local {
			skipped = append(skipped, rule.id)
		}
	}
	slices.Sort(skipped)
	return skipped, nil
}

// isFileLocal asks a rule whether it is file-local, and reports whether the call returned. The assertion names the
// method's shape rather than FileLocal, so the host-data lint can see that it reaches only a bool.
func isFileLocal(rule Rule) (local, returned bool) {
	optIn, ok := rule.(interface{ FileLocal() bool })
	if !ok {
		return false, true
	}
	returned = callRule(func() { local = optIn.FileLocal() })
	return local, returned
}
