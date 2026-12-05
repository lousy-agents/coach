package codesignal

// forChange is the state a change is judged by: a layer-bypass finding is also indeterminate on a side whose bypass phase was
// incomplete, and every other rule's finding is judged by the state as it is.
func (s projectLifecycleIndeterminacy) forChange(change ProjectChange) projectLifecycleIndeterminacy {
	if change.RuleID != LayerBypassRuleID {
		return s
	}
	s.headIncomplete = s.headIncomplete || s.bypassHeadIncomplete
	s.baseIncomplete = s.baseIncomplete || s.bypassBaseIncomplete
	return s
}
