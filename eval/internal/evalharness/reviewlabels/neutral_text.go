package reviewlabels

import "regexp"

var (
	toolAtStart = regexp.MustCompile(`^Coach( codesignal)?\b`)
	toolName    = regexp.MustCompile(`(?i)\bcoach( codesignal)?\b|\bcodesignal\b`)
	// ruleName is a rule of Coach. Its first word is the rule's family, so a name of the code under review stays.
	ruleName = regexp.MustCompile(`\b(architecture|complexity|coupling|project|security|state|structure)\.[a-z]+(_[a-z]+)+\b`)
)

// neutral takes out the words that name Coach, because only its two arms have them.
func neutral(sentence string) string {
	sentence = toolAtStart.ReplaceAllString(sentence, "The tool")
	sentence = toolName.ReplaceAllString(sentence, "the tool")
	return ruleName.ReplaceAllString(sentence, "[rule]")
}
