package doctor

import "strings"

// excludePattern is one of claudeMdExcludes' patterns, ready to match paths with. Claude Code matches them with the
// picomatch library, which these files read as it does, for the syntax they know (docs/doctor/claude-code-load-set.md).
type excludePattern struct {
	negated bool
	steps   matchSteps
}

// newExcludePattern reads text. It reports false when text holds syntax doctor does not know, where what it excludes
// is not known. A ./ before the ! and each one after it say nothing. tick counts a step for each character or group.
func newExcludePattern(text string, tick func() bool) (excludePattern, bool) {
	text, negated := strings.CutPrefix(strings.TrimPrefix(strings.ReplaceAll(text, `\`, "/"), "./"), "!")
	if negated && (strings.HasPrefix(text, "!") || strings.HasPrefix(text, "(")) {
		return excludePattern{}, false
	}
	for strings.HasPrefix(text, "./") {
		text = text[len("./"):]
	}
	parser := excludeParser{text: text, tick: tick}
	whole := parser.pattern()
	return excludePattern{negated: negated, steps: newMatchSteps(whole)}, !parser.unknown
}

// excludes reports whether the pattern takes in path, an absolute one.
func (p excludePattern) excludes(path string, tick func() bool) bool {
	return p.negated != p.steps.match(path, tick)
}
