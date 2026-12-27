package doctor

// rulesInScope returns the custom rules that the run runs, and what the report says of its scope. A scoped run asks each rule
// whether it is file-local. One that panics there is not run, and a notice says why (consensus panel round 16, Q4).
func (w *walker) rulesInScope(rules []customRule) (run []customRule, scope Scope) {
	if w.scope == nil {
		return rules, w.scope.report(w.spec, nil)
	}
	skipped := []string{}
	for _, rule := range rules {
		local, returned := isFileLocal(rule.rule)
		if !returned {
			w.rules.notices = append(w.rules.notices, ruleFailed(rule.id, ReasonRulePanicked, 0))
		}
		if local {
			run = append(run, rule)
		} else {
			skipped = append(skipped, rule.id)
		}
	}
	return run, w.scope.report(w.spec, skipped)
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
