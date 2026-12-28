package noshow

import (
	"github.com/lousy-agents/coach/pkg/noshow/internal/claudefront"
	"github.com/lousy-agents/coach/pkg/noshow/internal/yamlblock"
)

const rulePathsKey = "paths"

// claudeReading is what Claude Code reads from a file's frontmatter: the paths of a rule, and the values of the reference keys
// of any file. No agent documents how it reads those in other files, so noshow reads them the same way.
type claudeReading struct {
	keys       keyReading
	references []frontmatterString
}

func readClaudeFrontmatter(text []byte, block claudefront.Block, isRule, withReferences bool, tick func() bool) claudeReading {
	ruleNames, references := []string{}, []string{}
	if isRule {
		ruleNames = ruleKeyNames
	}
	if withReferences {
		references = referenceKeys
	}
	body := text[block.Start:block.End]
	if !mayGiveKey(body, ruleNames) && !mayGiveKey(body, references) {
		return claudeReading{}
	}
	keys, err := claudefront.Read(body, tick)
	if err != nil {
		return claudeReading{keys: unreadKeys(keyFinder{text: text, start: block.Start, end: block.End, tick: tick}, isRule, references, err)}
	}
	read := claudeReading{}
	if isRule {
		read.keys = readRulePaths(text, block, keys, tick)
	}
	if withReferences {
		read.references = claudeReferences(keys, block.Start, tick)
	}
	return read
}

// claudeReferences returns what the reference keys give, placed in the text that the block starts at start of.
func claudeReferences(keys claudefront.Keys, start int, tick func() bool) []frontmatterString {
	var found []frontmatterString
	for _, name := range referenceKeys {
		keys.Strings(name, func(value string, at yamlblock.Span) bool {
			found = append(found, frontmatterString{text: []byte(value), offset: start + at.Start, end: start + at.End})
			return tick()
		})
	}
	return found
}

func readRulePaths(text []byte, block claudefront.Block, keys claudefront.Keys, tick func() bool) keyReading {
	read := keyReading{}
	place := keyFinder{text: text, start: block.Start, end: block.End, tick: tick}
	checks := newPatternChecks(text, block.Start)
	keys.Patterns(tick, func(pattern claudefront.Pattern) {
		read.patterns.add(pattern.Text)
		checks.look(pattern)
	})
	read.unmatchable = checks.problems
	value, found := keys.Value(rulePathsKey)
	if found && !value.IsNull() && (!value.IsList() || value.HasItems()) {
		hasText := false
		keys.Strings(rulePathsKey, func(string, yamlblock.Span) bool { hasText = true; return false })
		if !hasText && tick() {
			read.problem = place.problem(rulePathsKey, keyHasNoText)
		}
	}
	if read.givesPaths = givesPaths(keys); !read.givesPaths {
		read.problem = otherKeyProblem(keys, place)
	}
	read.patterns.count()
	return read
}
