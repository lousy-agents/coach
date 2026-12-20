package doctor

import "strings"

// agentContext is the context of dir under the spec's own anchors.
func (s specData) agentContext(dir string) string {
	return contextFor(s.anchorPaths(), dir)
}

// contextFor returns a path that stands for dir in the agent-file test: for every name below it, a path below the
// result is an agent file exactly when the same path below dir is one, so a copy through a link can ask once per
// real folder and context instead of once per path (consensus panel Q15). dir itself is the answer when it is a
// catalog location's path or a harness's indicator, or a folder above one, which are few. Otherwise only three facts
// about dir matter: the deepest such path it lies inside, which decides the catalog and indicator matches, and
// whether it ends in .claude, or holds .claude/rules, below its first segment, which decides a nested rule.
func contextFor(anchors []string, dir string) string {
	deepest := ""
	for _, anchor := range anchors {
		if anchor == dir || isBelow(anchor, dir) {
			return dir
		}
		if isBelow(dir, anchor) && len(anchor) > len(deepest) {
			deepest = anchor
		}
	}
	context := unnamed
	if deepest != "" {
		context = deepest + "/" + unnamed
	}
	return context + nestedRuleSuffix(dir)
}

// anchorPaths are the catalog's location paths and the harnesses' indicators, without a trailing "/".
func (s specData) anchorPaths() []string {
	var anchors []string
	for _, location := range s.Catalog.Locations {
		anchors = append(anchors, location.Path)
	}
	for _, harness := range s.Harnesses {
		for _, indicator := range harness.PrimaryIndicators {
			anchors = append(anchors, strings.TrimSuffix(indicator, "/"))
		}
	}
	return anchors
}

// nestedRuleSuffix is what of dir's own segments decides isNestedClaudeRule for a path below it.
func nestedRuleSuffix(dir string) string {
	segments := strings.Split(dir, "/")
	for index := 1; index+1 < len(segments); index++ {
		if segments[index] == ".claude" && segments[index+1] == "rules" {
			return "/.claude/rules"
		}
	}
	if len(segments) > 1 && segments[len(segments)-1] == ".claude" {
		return "/.claude"
	}
	return ""
}
