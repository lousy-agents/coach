package evalharness

// judge sets the status of the rule from its rows, and the result from the violations about it.
func (r *detectionRuleReport) judge(violations []violation) {
	r.setStatus()
	for _, found := range violations {
		if found.rule == r.RuleID {
			r.Result = detectionFail
			if found.kind == violationPromote {
				r.Result = detectionNowCovered
			}
		}
	}
}

func (r *detectionRuleReport) setStatus() {
	switch {
	case r.Fire+r.MustNotFire > 0:
		r.Status, r.Result = ruleCovered, detectionPass
	case r.KnownMiss+r.Contested > 0:
		r.Status, r.Reason = ruleKnownMiss, reasonOnlyMiss
		if r.KnownMiss > 0 {
			r.Result = detectionMiss
		}
	default:
		r.Status, r.Reason = ruleNotCovered, reasonNoRow
	}
}
