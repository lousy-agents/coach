package doctor

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// ruleOtherKeys are the keys that say which files a rule is for to whoever wrote them, and nothing to Claude Code: paths
// written otherwise, then the keys that Cursor and GitHub Copilot use.
var ruleOtherKeys = []struct {
	name   string
	status keyStatus
}{
	{"path", keyWrongName}, {"Paths", keyWrongName}, {"PATHS", keyWrongName},
	{"globs", keyOtherTool}, {applyToKey, keyOtherTool},
}

// ruleKeyNames are the keys whose values say something about which files a rule is for.
var ruleKeyNames = func() []string {
	names := []string{rulePathsKey}
	for _, key := range ruleOtherKeys {
		names = append(names, key.name)
	}
	return names
}()

// givesPaths reports whether the rule has paths that are not empty.
func givesPaths(keys claudefront.Keys) bool {
	value, found := keys.Value(rulePathsKey)
	return found && !isEmptyValue(value)
}

// otherKeyProblem finds the first of the other keys that limits the rule to some files, in a rule that gives no paths.
func otherKeyProblem(keys claudefront.Keys, place keyFinder) keyProblem {
	for _, key := range ruleOtherKeys {
		if limitsRule(keys, key.name) {
			problem := place.problem(key.name, key.status)
			problem.key = rulePathsKey
			return problem
		}
	}
	return keyProblem{}
}

func isEmptyValue(value yamlblock.Value) bool {
	text, isText := value.Text()
	return value.IsNull() || isText && strings.TrimSpace(text) == "" || value.IsList() && !value.HasItems()
}

// limitsRule reports whether a value of the key name holds a pattern that names some files and not all. Cursor uses no globs
// of a rule that it always applies.
func limitsRule(keys claudefront.Keys, name string) bool {
	if always, found := keys.Value("alwaysApply"); name == "globs" && found && always.IsTrue() {
		return false
	}
	var patterns []string
	keys.Strings(name, func(text string, _ yamlblock.Span) bool {
		patterns = append(patterns, strings.Split(text, ",")...)
		return true
	})
	return limitsRuleTo(patterns)
}

// limitsRuleTo reports whether patterns name some files, and none of them every file.
func limitsRuleTo(patterns []string) bool {
	limits := false
	for _, pattern := range patterns {
		switch strings.TrimSpace(pattern) {
		case "":
		case "*", "**", "**/*", "**/**":
			return false
		default:
			limits = true
		}
	}
	return limits
}
