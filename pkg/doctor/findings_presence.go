package doctor

import (
	"slices"
	"strings"
)

// presenceFindings gives a presence rule's finding: one, when its harness is in use and no file the walk admitted is
// one of the rule's paths or lies below one. It gives none where the walk could not see a place that may hold such a file;
// the run is incomplete already. It gives none either where such a file is a link that claudeMdExcludes names, or one to
// nothing, which has a finding of its own, since the link is there.
func (w *walker) presenceFindings(c criterion, args fileExistsArgs) []Finding {
	if w.mayHide(args) || w.hasLinkOf(args) {
		return nil
	}
	evidence := ""
	for _, file := range w.classification().sorted {
		if presenceMatches(args, file.path) {
			return nil
		}
		if evidence == "" && w.spec.harnessOf(file.path) == args.Harness {
			evidence = file.path
		}
	}
	text, found := presenceTexts[args.Harness]
	if !found {
		text = findingText{problem: "A harness in use in this repository has none of the files it loads instructions from.",
			remediation: "Add one of the files the rule names."}
	}
	if w.ignoresOneOf(args) {
		text.problem += ignoredDoesNotCount
		text.remediation += keepIgnoredRemediation
	}
	finding := newFinding(c, args.Paths[0])
	finding.Subject = RepositoryText{Text: args.Paths[0]}
	finding.Evidence = cutRepositoryText([]byte(evidence))
	finding.Problem, finding.Remediation = text.problem, text.remediation
	return []Finding{finding}
}

func (w *walker) hasLinkOf(args fileExistsArgs) bool {
	return slices.ContainsFunc(w.excludedLinks, func(path string) bool { return presenceMatches(args, path) }) ||
		slices.ContainsFunc(w.danglingLinks, func(link danglingLink) bool { return link.isOneOf(args) || link.isAtOrAbove(args.Paths) })
}

// ignoresOneOf reports whether git ignores a file that would otherwise be one the rule looks for.
func (w *walker) ignoresOneOf(args fileExistsArgs) bool {
	for path := range w.ignoredLoads.paths {
		if presenceMatches(args, path) {
			return true
		}
	}
	return slices.ContainsFunc(args.Paths, func(path string) bool { return w.hasNotice(NoticeIgnoredAgentFile, path) })
}

// presenceMatches reports a file that is one of the rule's paths or lies below one that names a directory, or, with
// match_basename, has the name of one with no "/".
func presenceMatches(args fileExistsArgs, file string) bool {
	for _, want := range args.Paths {
		switch {
		case file == want, strings.HasSuffix(want, "/") && strings.HasPrefix(file, want):
			return true
		case args.MatchBasename && !strings.Contains(want, "/") && baseName(file) == want:
			return true
		}
	}
	return false
}

// harnessesInUse returns the harnesses that own at least one file the walk admitted; shared and no harness put none
// in use (docs/doctor/spec.md, "When a harness is in use").
func (w *walker) harnessesInUse() map[string]bool { return w.classification().inUse }
