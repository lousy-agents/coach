package doctor

import (
	"errors"
	"slices"
)

// ruleResults holds what the custom rules gave: their findings, which the report orders with the built-in ones, and
// their check-failed notices, in the order of Input.Rules.
type ruleResults struct {
	findings []Finding
	notices  []Notice
}

// runRules runs each custom rule once the built-in checks have run, in the order of Input.Rules (AC-7.1). Each gets
// its own copy of the facts and a reader of the files the walk admitted, closed once its Check returns (AC-7.3). The
// run stops at the first rule whose read the FS panics in, and ends as cancelled once the caller's context has ended,
// also when that happened during the last rule, whose own result may rest on reads the context cut short (DR-13,
// review round 1, M1). A rule that panics in Check gets a notice, and the next rule runs (consensus panel round 15, Q1).
func (w *walker) runRules(rules []customRule) {
	if len(rules) == 0 {
		return
	}
	facts := w.facts(true)
	files := w.admittedFiles()
	for _, rule := range rules {
		if err := w.ctx.Err(); err != nil {
			w.endByContext(err)
			return
		}
		if !w.runRule(rule, cloneFacts(facts), files) {
			return
		}
	}
}

// runRule runs one rule and records what it gave, and reports whether the run may go on.
func (w *walker) runRule(rule customRule, facts Facts, files admittedFiles) bool {
	reader := w.newRuleReader(files)
	var found []Finding
	var err error
	returned := callRule(func() { found, err = rule.rule.Check(w.ctx, RuleInput{Facts: facts, Reader: reader}) })
	panicked := reader.close()
	switch {
	case panicked:
		w.end(errFSPanicked)
		return false
	case !returned:
		w.rules.notices = append(w.rules.notices, ruleFailed(rule.id, ReasonRulePanicked, 0))
		return w.continueAfterRule()
	case err != nil && w.ctx.Err() != nil:
		w.endByContext(w.ctx.Err())
		return false
	case err != nil && w.scope != nil && isOutOfScope(err):
		w.leaveOpen(openPlace{path: ".", reason: ReasonOutOfScope}, rule.id, Range{})
		return true
	case err != nil:
		w.rules.notices = append(w.rules.notices, ruleFailed(rule.id, ReasonRuleError, 0))
		return true
	}
	w.keepRuleFindings(rule.id, found)
	return w.continueAfterRule()
}

// isOutOfScope asks an error of a rule, which may have methods of its own, whether it is ErrOutOfScope.
func isOutOfScope(err error) (is bool) {
	callRule(func() { is = errors.Is(err, ErrOutOfScope) })
	return is
}

// continueAfterRule ends the run as cancelled once the caller's context has ended during a rule, the last one included,
// whose result may rest on reads the context cut short (DR-13, review round 1, M1), and reports whether the run may go
// on.
func (w *walker) continueAfterRule() bool {
	if err := w.ctx.Err(); err != nil {
		w.endByContext(err)
		return false
	}
	return true
}

// keepRuleFindings keeps the findings that meet the contract, in the report's order, up to max_findings_per_rule. It
// gives one check-failed notice counting those that break the contract and naming the clauses they break (OQ-34,
// consensus panel round 15, Q2), and one limit-reached notice counting those past the limit (Q5). Fingerprints are
// counted by location, then in the order the rule returned its findings, and before the cut, so neither a sibling's
// priority, nor the cut, nor the rule's order at different locations changes a kept finding's fingerprint (review
// round 2, R2-M1; consensus panel round 17, Q2).
func (w *walker) keepRuleFindings(id string, found []Finding) {
	kept := make([]Finding, 0, min(len(found), w.limits.MaxFindingsPerRule))
	broken := 0
	var fields []string
	for _, finding := range found {
		if breaks := contractBreaks(id, finding); len(breaks) > 0 {
			broken++
			fields = append(fields, breaks...)
			continue
		}
		kept = append(kept, ownedFinding(id, finding, w.limits.MaxRelatedLocations))
	}
	if broken > 0 {
		notice := ruleFailed(id, ReasonInvalidFinding, broken)
		slices.Sort(fields)
		notice.Detail.Fields = slices.Compact(fields)
		w.rules.notices = append(w.rules.notices, notice)
	}
	slices.SortStableFunc(kept, compareLocations)
	identify(kept)
	slices.SortStableFunc(kept, compareFindings)
	if left := len(kept) - w.limits.MaxFindingsPerRule; left > 0 {
		kept = kept[:w.limits.MaxFindingsPerRule]
		w.rules.notices = append(w.rules.notices, newNotice(NoticeLimitReached, ".", NoticeDetail{
			Limit: "max_findings_per_rule", Value: int64(w.limits.MaxFindingsPerRule), RuleID: id, Count: left,
		}))
	}
	w.rules.findings = append(w.rules.findings, kept...)
}

// ruleFailed is the check-failed notice for a custom rule that could not decide its result, at the root, since a rule
// checks the whole tree.
func ruleFailed(id string, reason NoticeReason, count int) Notice {
	return newNotice(NoticeCheckFailed, ".", NoticeDetail{Reason: reason, RuleID: id, Count: count})
}
