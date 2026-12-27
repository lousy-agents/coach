package doctor

import (
	"slices"
	"strings"
)

// cycleView is a real folder and what an agent looks for in it.
type cycleView struct{ real, places string }

// key tells apart what an agent looks for below link from what it looks for below another link to the same folder. Where
// claudeMdExcludes may name one and not the other, each stands for itself, by first, the link back up that the way to it starts
// with. So does a link that a hook goes through, since it uses a file behind that one and not behind the other.
func (c *cyclePlaces) key(link, first string, places []placeBelow) string {
	parts := []string{}
	if len(c.excludes.patterns) > 0 && (baseName(link) == ".claude" || holdsClaudeRules(link)) {
		parts = append(parts, first)
	}
	for _, place := range places {
		parts = append(parts, place.Pattern, strings.Join(place.rests, " "))
		if place.When == whenNotBelowSkill && !c.holds(*place.linkPlace, link+"/"+skillFileName) {
			parts = append(parts, "-")
		}
		if place.isOwn {
			parts = append(parts, "+")
		}
		if place.When == whenUsedByHook {
			parts = append(parts, link)
		}
	}
	return strings.Join(parts, "\n")
}

func (p placeBelow) takesIn(from string) bool {
	return slices.ContainsFunc(p.rests, func(rest string) bool { return takesIn(rest, from) })
}

func (p placeBelow) goesBelow(from string) bool { return len(p.restsAfter(from)) > 0 }

// isLost reports a place where the agent loses what a link to nothing was to lead to.
func (p placeBelow) isLost() bool { return p.isNamed() || p.isOwn && p.Loses != "" && !p.Warns }

// goesOn reports a place whose files the agent looks for in folders below.
func (p placeBelow) goesOn() bool {
	return p.isNamed() && slices.ContainsFunc(p.rests, func(rest string) bool { return strings.Contains(rest, "/") || rest == "**" })
}

// dependsOnWay reports a place whose file the agent finds by one way to its folder and not by another: it looks only so many
// folders down, or not in every folder, or a hook uses it by that way. Where it looks everywhere, a link to a folder that it goes through anyway adds nothing.
func (p placeBelow) dependsOnWay() bool {
	return p.isNamed() && (p.When != "" || slices.ContainsFunc(p.rests, func(rest string) bool { return !strings.HasPrefix(rest, "**") }))
}
