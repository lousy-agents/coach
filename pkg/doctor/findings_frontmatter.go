package doctor

import "slices"

// keyProblems gathers the problems with the keys that say which files a file is for, one for each real file and key.
type keyProblems struct {
	found   []fileKeyProblem
	at      map[string]int
	notices []Notice
}

// fileKeyProblem is a problem at the first path that leads to its file, with the others that the agent loads it at.
type fileKeyProblem struct {
	keyProblem
	path   string
	others []string
}

// note keeps the problem found at file. Files come in path order.
func (p *keyProblems) note(file walkedFile, problem keyProblem) {
	if problem.status == "" {
		return
	}
	if p.at == nil {
		p.at = map[string]int{}
	}
	id := problem.key + " " + file.real
	if at, found := p.at[id]; found {
		p.found[at].others = append(p.found[at].others, file.path)
		return
	}
	p.at[id] = len(p.found)
	p.found = append(p.found, fileKeyProblem{keyProblem: problem, path: file.path})
}

// findings returns the findings of the rule c, at most limits.MaxFindingsPerRule of them, with one notice that counts the
// rest.
func (p *keyProblems) findings(c criterion, args frontmatterKeyArgs, limits Limits) []Finding {
	found := []Finding{}
	leftOut := 0
	for _, problem := range p.found {
		switch {
		case problem.key != args.Key || !slices.Contains(args.Problems, string(problem.status)):
		case len(found) == limits.MaxFindingsPerRule:
			leftOut++
		default:
			found = append(found, problem.finding(c, limits.MaxRelatedLocations))
		}
	}
	if leftOut > 0 {
		p.notices = append(p.notices, newNotice(NoticeLimitReached, ".", NoticeDetail{
			Limit: "max_findings_per_rule", Value: int64(limits.MaxFindingsPerRule), RuleID: c.ID, Count: leftOut,
		}))
	}
	return found
}

func (p fileKeyProblem) finding(c criterion, maxRelated int) Finding {
	finding := newFinding(c, p.path)
	text := keyTexts[p.status]
	finding.Problem, finding.Remediation = text.problem, text.remediation
	finding.Subject, finding.Evidence = RepositoryText{Text: p.key}, p.evidence
	if isAmbiguous[p.status] {
		finding.Confidence, finding.Basis = ConfidenceMedium, BasisHeuristic
	}
	at := p.at
	finding.Range = &at
	for _, path := range p.others[:min(len(p.others), maxRelated)] {
		related := p.at
		finding.RelatedLocations = append(finding.RelatedLocations, Location{Path: path, Range: &related})
	}
	finding.RelatedLocationsLeftOut = max(len(p.others)-maxRelated, 0)
	return finding
}

// isAmbiguous holds the problems of a key that VS Code reads: whether another tool reads it in the same way is not known.
var isAmbiguous = setOf(keyNotYAML, keyTextAfterQuotes, keyReadsDiffer, keyNotClosed)

// These end what a finding says is wrong, as each kind of problem has the same effect.
const (
	loadsForEveryFile = " so it ignores paths and loads the rule for every file."
	neverApplies      = " so no file you work on in VS Code brings these instructions in."
	quotedApplyTo     = `Write the patterns as one text in double quotes, with commas between them, as in applyTo: "**/*.ts,**/*.tsx".`
)

// keyTexts say what is wrong with a key and what to do about it. A rule loads for every file when its paths are not read, and
// a Copilot instruction file for none.
var keyTexts = map[keyStatus]findingText{
	keyUnparsed: {
		problem:     "Claude Code cannot parse this rule's frontmatter as YAML," + loadsForEveryFile,
		remediation: `Make the frontmatter valid YAML. Put double quotes around each pattern, as in - "**/*.ts": without them, one that starts with *, { or [ is not text in YAML. Several patterns are one text, as in paths: "src/**,lib/**", or a list. If paths is right already, the mistake is in another key, or a --- inside the frontmatter ends it early. If the rule is meant for every file, remove paths.`,
	},
	keyTooLong: {
		problem:     "This rule's frontmatter is longer than the 65,536 characters Claude Code reads," + loadsForEveryFile,
		remediation: "Shorten the frontmatter, for example by moving its text below the closing --- line.",
	},
	keyNotInMapping: {
		problem:     "This rule's frontmatter is not one set of YAML keys and values, which Claude Code needs," + loadsForEveryFile,
		remediation: "Write each key on a line of its own as key: value, with a space after the colon, and with no list item, text or ... line beside the keys.",
	},
	keyHasNoText: {
		problem:     "The paths key of this rule holds no text, only empty items or what YAML reads as a number, true or false, or keys, and Claude Code takes only text as a pattern," + loadsForEveryFile,
		remediation: `Give paths one or more patterns in double quotes, as in paths: "src/**/*.ts". If the rule is meant for every file, remove paths.`,
	},
	keyIsList: {
		problem:     "This applyTo is a list to VS Code, which takes only text there," + neverApplies,
		remediation: quotedApplyTo,
	},
	keyIsMapping: {
		problem:     "This applyTo is a mapping to VS Code, which takes only text there," + neverApplies,
		remediation: quotedApplyTo,
	},
	keyNotRead: {
		problem:     "VS Code finds no applyTo in this file's frontmatter, though one is written there," + neverApplies,
		remediation: quotedApplyTo + " Put it on a line of its own at the left margin, with a space after the colon, close every quote and bracket in the lines above it, and put any value above it that starts with a quote, [ or { in quotes as a whole.",
	},
	keyNotYAML: {
		problem:     "VS Code reads this applyTo, but the frontmatter is not valid YAML, so another tool that reads the file, such as Copilot on GitHub.com, may read no applyTo or another one.",
		remediation: `Put double quotes around the value, as in applyTo: "**/*.ts", give each key once, and quote any other value that holds a colon and a space or starts with a special character. If this line is right already, the mistake is in another line: a backslash in double quotes is written twice.`,
	},
	keyTextAfterQuotes: {
		problem:     "VS Code reads only the text in the first quotes of this applyTo and drops the rest of the line, and the line is not valid YAML, so another tool that reads the file, such as Copilot on GitHub.com, may read no applyTo or another one.",
		remediation: quotedApplyTo,
	},
	keyReadsDiffer: {
		problem:     "VS Code reads a different value from this applyTo than a YAML parser does, so Copilot may apply the file to other files in one place than in another.",
		remediation: `Write the value as plain text in double quotes, as in applyTo: "**/*.ts", with no anchor, alias, tag or merge key.`,
	},
	keyNotClosed: {
		problem:     "This file's frontmatter has no closing --- line. VS Code reads its applyTo all the same, but another tool that reads the file, such as Copilot on GitHub.com, may take it for text.",
		remediation: "Add a line of --- after the last key.",
	},
}
