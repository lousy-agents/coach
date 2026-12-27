package doctor

import (
	"encoding/json"
	"slices"
	"strings"
)

const danglingLinkMethod = "inventory.danglingLink"

// danglingLinkArgs: the rule finds each symbolic link that leads to nothing at one of Places, the first that takes it in.
type danglingLinkArgs struct {
	Places []linkPlace `json:"places"`
}

// linkPlace is where a link to nothing costs an agent something: from the paths that Pattern takes in, Agent loads no
// Loses, or, where it loads no file by its name, NeededBy finds nothing there. Note is what else to know, and Warns says that
// the loss depends on more than the link. A place with a When counts only where that holds.
type linkPlace struct {
	Pattern  string `json:"pattern"`
	Agent    string `json:"agent"`
	Loses    string `json:"loses"`
	NeededBy string `json:"needed_by"`
	Note     string `json:"note"`
	Warns    bool   `json:"warns"`
	// SaysSo is set when the agent itself reports that nothing is there.
	SaysSo bool           `json:"says_so"`
	When   placeCondition `json:"when"`
}

// placeCondition is what a linkPlace asks of the tree.
type placeCondition string

const (
	// whenNotBelowSkill holds outside the folder of another skill, below which the agent looks for none.
	whenNotBelowSkill placeCondition = "not-below-skill"
	// whenUsedByHook holds where a hook in Claude Code's settings uses what is at the path or below it.
	whenUsedByHook placeCondition = "used-by-hook"
	// whenNoOtherAgentsMD holds where the folder has no AGENTS.md, in these or other letters, that an agent goes by instead.
	whenNoOtherAgentsMD placeCondition = "no-other-agents-md"
)

func (p linkPlace) isValid() bool {
	return isRepoPath(p.Pattern) && p.Agent != "" && (p.Loses == "") != (p.NeededBy == "") && (p.Warns || p.NeededBy == "") &&
		slices.Contains([]placeCondition{"", whenNotBelowSkill, whenUsedByHook, whenNoOtherAgentsMD}, p.When)
}

func decodeDanglingLinkArgs(raw json.RawMessage, _ specData) (checkArgs, error) {
	args, err := decodeArgs(raw, func(args danglingLinkArgs) error {
		return firstUnmet(
			require(len(args.Places) > 0, "places is required"),
			require(!slices.ContainsFunc(args.Places, func(place linkPlace) bool { return !place.isValid() }),
				"places holds one without a pattern, an agent or one of loses and needed_by, a needed_by that does not warn, or an unknown when"),
		)
	})
	return checkArgs{danglingLink: args}, err
}

// linkPlaces returns the places of the rule that finds links to nothing, in the order in which the first that takes a path in
// decides.
func (s specData) linkPlaces() []linkPlace {
	at := slices.IndexFunc(s.Criteria, func(c criterion) bool { return c.args.danglingLink != nil })
	if at < 0 {
		return nil
	}
	return s.Criteria[at].args.danglingLink.Places
}

// reportsLinkAt reports whether a rule finds a link that leads to nothing at path.
func (s specData) reportsLinkAt(path string) bool {
	return slices.ContainsFunc(s.linkPlaces(), func(place linkPlace) bool { return takesIn(place.Pattern, path) })
}

// isFile reports a place whose pattern ends in a file's name, which has an extension.
func (p linkPlace) isFile() bool { return strings.LastIndexByte(baseName(p.Pattern), '.') > 0 }

// isNamed reports a place that says by its name that the agent loads what is there: a file, a folder of them, or a script
// that a hook runs. A place for any name does not.
func (p linkPlace) isNamed() bool {
	return p.Loses != "" && !p.Warns && (p.When == whenUsedByHook || !strings.HasSuffix(p.Pattern, "*"))
}
