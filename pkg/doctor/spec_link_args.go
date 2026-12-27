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

// linkPlace is where a link to nothing costs an agent something: Agent loads no Loses from the paths that Pattern takes in.
// Note is what else to know, and Warns says that the loss depends on more than the link.
type linkPlace struct {
	Pattern string `json:"pattern"`
	Agent   string `json:"agent"`
	Loses   string `json:"loses"`
	Note    string `json:"note"`
	Warns   bool   `json:"warns"`
}

func decodeDanglingLinkArgs(raw json.RawMessage, _ specData) (checkArgs, error) {
	args, err := decodeArgs(raw, func(args danglingLinkArgs) error {
		return firstUnmet(
			require(len(args.Places) > 0, "places is required"),
			require(!slices.ContainsFunc(args.Places, func(place linkPlace) bool {
				return !isRepoPath(place.Pattern) || place.Agent == "" || place.Loses == ""
			}), "places holds one without a pattern, an agent or what it loses"),
		)
	})
	return checkArgs{danglingLink: args}, err
}

// placeOf returns the first place that takes path in.
func (a danglingLinkArgs) placeOf(path string) (linkPlace, bool) {
	at := slices.IndexFunc(a.Places, func(place linkPlace) bool { return takesIn(place.Pattern, path) })
	if at < 0 {
		return linkPlace{}, false
	}
	return a.Places[at], true
}

// takesIn matches path with pattern, in which ** stands for any number of folders, or for all that is below one at its
// end, and a * for any part of one name.
func takesIn(pattern, path string) bool {
	segment, rest, more := strings.Cut(pattern, "/")
	name, below, isFolder := strings.Cut(path, "/")
	switch {
	case segment == "**" && !more:
		return path != ""
	case segment == "**":
		return takesIn(rest, path) || isFolder && takesIn(pattern, below)
	case !matchesName(segment, name) || more != isFolder:
		return false
	}
	return !more || takesIn(rest, below)
}

func matchesName(pattern, name string) bool {
	start, end, isOpen := strings.Cut(pattern, "*")
	if !isOpen {
		return pattern == name
	}
	return len(name) >= len(start)+len(end) && strings.HasPrefix(name, start) && strings.HasSuffix(name, end)
}

// linkPlaceAt returns the place of the rule that finds a link that leads to nothing at path.
func (s specData) linkPlaceAt(path string) (linkPlace, bool) {
	for _, c := range s.Criteria {
		if c.args.danglingLink == nil {
			continue
		}
		if place, found := c.args.danglingLink.placeOf(path); found {
			return place, true
		}
	}
	return linkPlace{}, false
}

// reportsLinkAt reports whether a rule finds a link that leads to nothing at path.
func (s specData) reportsLinkAt(path string) bool {
	_, found := s.linkPlaceAt(path)
	return found
}

// isFile reports a place whose pattern ends in a file's name, which has an extension.
func (p linkPlace) isFile() bool { return strings.LastIndexByte(baseName(p.Pattern), '.') > 0 }
