package noshow

import "strings"

// agentContext is the context of dir under the spec's own anchors.
func (s specData) agentContext(dir string) string {
	return contextFor(s.anchorPaths(), dir)
}

// contextFor returns a path that stands for dir in the agent-file test: for every name below it, a path below the
// result is an agent file exactly when the same path below dir is one, so a copy through a link can ask once per
// real folder and context instead of once per path (consensus panel Q15). dir itself is the answer when it is a
// catalog location's path or a harness's indicator, or a folder above one, which are few. Otherwise only these facts
// about dir matter: the deepest such path it lies inside, which decides the catalog and indicator matches, whether it ends
// in .claude, or holds .claude/rules, below its first segment, which decides a nested rule, and whether it is a .claude/skills
// there or a folder right in one, which decides a nested skill. A skill's folder may be named .claude, which keeps both.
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
	return context + nestedSuffix(dir)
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

// nestedSuffix is what of dir's own segments decides isNestedClaudeRule and isNestedClaudeSkill for a path below it.
func nestedSuffix(dir string) string {
	segments := strings.Split(dir, "/")
	for index := 1; index+1 < len(segments); index++ {
		if segments[index] == ".claude" && segments[index+1] == "rules" {
			return "/.claude/rules"
		}
	}
	last := len(segments) - 1
	switch {
	case last >= 3 && segments[last-2] == ".claude" && segments[last-1] == "skills" && segments[last] == ".claude":
		return "/.claude/skills/.claude"
	case last >= 1 && segments[last] == ".claude":
		return "/.claude"
	case last >= 2 && segments[last-1] == ".claude" && segments[last] == "skills":
		return "/.claude/skills"
	case last >= 3 && segments[last-2] == ".claude" && segments[last-1] == "skills":
		return "/.claude/skills/" + unnamed
	}
	return ""
}
