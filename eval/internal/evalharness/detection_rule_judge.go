package evalharness

// judge sets the status of the rule from its rows, and the result from the violations about it.
func (r *detectionRuleReport) judge(violations []violation) {
	r.setStatus()
	for _, found := range violations {
		r.record(found)
	}
}

// record marks the rule failed by a violation that is about it, or as a known miss that now fires.
func (r *detectionRuleReport) record(found violation) {
	if found.rule != r.RuleID {
		return
	}
	r.Result = detectionFail
	if found.kind == violationPromote {
		r.Result = detectionNowCovered
	}
}
