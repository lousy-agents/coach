package doctor

// findings returns the findings of the rule c, at most limits.MaxFindingsPerRule of them, with one notice that counts the
// rest.
func (s *mentionState) findings(c criterion, limits Limits) []Finding {
	found := []Finding{}
	for _, file := range s.found {
		kept := file.broken[:min(len(file.broken), limits.MaxFindingsPerRule-len(found))]
		s.leftOut += len(file.broken) - len(kept)
		for _, mention := range kept {
			found = append(found, file.finding(c, mention, limits.MaxRelatedLocations))
		}
	}
	if s.leftOut > 0 {
		s.notices = append(s.notices, newNotice(NoticeLimitReached, ".", NoticeDetail{
			Limit: "max_findings_per_rule", Value: int64(limits.MaxFindingsPerRule), RuleID: c.ID, Count: s.leftOut,
		}))
	}
	return found
}

func (f fileMentions) finding(c criterion, mention brokenMention, maxRelated int) Finding {
	finding := newFinding(c, f.path)
	text := mentionTexts[mention.fault]
	finding.Problem, finding.Remediation = text.problem, text.remediation
	finding.Subject, finding.Evidence = mention.subject, mention.evidence
	if text.severity != "" {
		finding.Severity, finding.Blocking, finding.Confidence, finding.Basis = text.severity, false, text.confidence, BasisHeuristic
	}
	at := mention.at
	finding.Range = &at
	for _, path := range f.others[:min(len(f.others), maxRelated)] {
		related := at
		finding.RelatedLocations = append(finding.RelatedLocations, Location{Path: path, Range: &related})
	}
	finding.RelatedLocationsLeftOut = max(len(f.others)-maxRelated, 0)
	return finding
}
