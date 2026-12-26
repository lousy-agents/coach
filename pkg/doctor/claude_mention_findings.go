package doctor

// findings returns the findings of the rule c, at most limits.MaxFindingsPerRule of them, with one notice that counts the
// rest.
func (s *mentionState) findings(c criterion, limits Limits) []Finding {
	found := []Finding{}
	leftOut := 0
	for _, file := range s.found {
		kept := file.broken[:min(len(file.broken), limits.MaxFindingsPerRule-len(found))]
		leftOut += len(file.broken) - len(kept)
		for _, mention := range kept {
			found = append(found, file.finding(c, mention, limits.MaxRelatedLocations))
		}
	}
	if leftOut > 0 {
		s.notices = append(s.notices, newNotice(NoticeLimitReached, ".", NoticeDetail{
			Limit: "max_findings_per_rule", Value: int64(limits.MaxFindingsPerRule), RuleID: c.ID, Count: leftOut,
		}))
	}
	return found
}

func (f fileMentions) finding(c criterion, mention brokenMention, maxRelated int) Finding {
	finding := newFinding(c, f.path)
	text := mentionTexts[mention.fault]
	finding.Problem, finding.Remediation = text.problem, text.remediation
	finding.Subject, finding.Evidence = mention.subject, mention.evidence
	if mention.isSoft {
		finding.Severity, finding.Blocking, finding.Confidence, finding.Basis = SeverityLow, false, ConfidenceLow, BasisHeuristic
		finding.Remediation = cannotTellMention + finding.Remediation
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

// cannotTellMention opens the remediation of a mention that may be no file.
const cannotTellMention = "Doctor cannot tell whether this is a mention or prose that starts with @. "

// notAMention ends the remediation of one that names nothing, since an agent that is only told how to make it load may add
// a junk file.
const notAMention = " If this is not meant as a file, such as a package, decorator, path alias, email address or example, put it in a code span whose backticks touch it, as in `@scope/name.js`; doctor then takes it for an example."

var mentionTexts = map[mentionFault]findingText{
	mentionMissing: {
		problem:     "This @ mention names a file that does not exist in the repository, so Claude Code loads nothing for it when this command or skill is used.",
		remediation: "Change it to name the file that is meant, with its path from the repository's root: Claude Code reads the path from the folder the session starts in. Do not create a file only to clear this finding." + notAMention,
	},
	mentionBeside: {
		problem:     "This @ mention names a file from the folder of this command or skill, but Claude Code finds no file by that path, so it loads nothing for it.",
		remediation: "Claude Code reads this path from the folder the session starts in; write it from the repository's root.",
	},
	mentionBackslash: {
		problem:     "Claude Code loads nothing for an @ mention whose path holds a backslash.",
		remediation: `Write / between folders, on Windows too. Put a path that holds a space in double quotes, as in @"docs/my notes.md".`,
	},
	mentionAlias: {
		problem:     "This is likely a path alias, such as @/ in a web project, since the repository holds the rest of its path, but Claude Code reads it as an @ mention of an absolute path outside the repository, so it does not load the file.",
		remediation: "If it is meant as a file, write its path from the repository's root, with no / in front." + notAMention,
	},
}
