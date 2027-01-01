package noshow

import "slices"

// findings returns the findings of the rule c, at most limits.MaxFindingsPerRule of them, with one notice that counts the
// rest.
func (p *keyProblems) findings(c criterion, args frontmatterKeyArgs, limits Limits) []Finding {
	found := []Finding{}
	leftOut := 0
	for _, file := range p.files {
		for _, problem := range file.problems {
			switch {
			case problem.key != args.Key || !slices.Contains(args.Problems, string(problem.status)):
			case len(found) == limits.MaxFindingsPerRule:
				leftOut++
			default:
				found = append(found, file.finding(c, problem, limits.MaxRelatedLocations))
			}
		}
		if args.areAboutPatterns() {
			leftOut += file.leftOut
		}
	}
	if leftOut > 0 {
		p.notices = append(p.notices, newNotice(NoticeLimitReached, ".", NoticeDetail{
			Limit: "max_findings_per_rule", Value: int64(limits.MaxFindingsPerRule), RuleID: c.ID, Count: leftOut,
		}))
	}
	return found
}

func (f keyProblemFile) finding(c criterion, problem keyProblem, maxRelated int) Finding {
	finding := newFinding(c, f.path)
	text := keyTexts[problem.status]
	finding.Problem, finding.Remediation = text.problem, text.remediation
	if isPatternStatus[problem.status] {
		finding.Problem += effectOnFiles[problem.reach] + effectOnRule[problem.rest]
	}
	finding.Subject, finding.Evidence = problem.subject, problem.evidence
	if isJudgment[problem.status] {
		finding.Confidence, finding.Basis = ConfidenceMedium, BasisHeuristic
	}
	if problem.status == keyUnquotedStar {
		finding.Severity = SeverityLow
	}
	at := problem.at
	finding.Range = &at
	for _, path := range f.others[:min(len(f.others), maxRelated)] {
		related := problem.at
		finding.RelatedLocations = append(finding.RelatedLocations, Location{Path: path, Range: &related})
	}
	finding.RelatedLocationsLeftOut = max(len(f.others)-maxRelated, 0)
	return finding
}
