package evalharness

// setStatus is covered when a fire or must_not_fire row names the rule, a documented known miss when only known_miss or
// contested rows do, and not covered, with the reason, when none does.
func (r *detectionRuleReport) setStatus() {
	switch {
	case r.Fire+r.MustNotFire > 0:
		r.Status, r.Result = ruleCovered, detectionPass
	case r.KnownMiss+r.Contested > 0:
		r.Status, r.Reason = ruleKnownMiss, reasonOnlyMiss
		r.Result = missResult(r.KnownMiss)
	default:
		r.Status, r.Reason = ruleNotCovered, reasonNoRow
	}
}

// missResult is a miss when a known_miss row names the rule, and no result when only a contested one does.
func missResult(knownMisses int) string {
	if knownMisses > 0 {
		return detectionMiss
	}
	return ""
}
