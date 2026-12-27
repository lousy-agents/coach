package doctor

import (
	"slices"
	"strings"
)

// cyclePlaces works out what an agent looks for below the links that lead back up.
type cyclePlaces struct {
	*walker
	// goingOn holds, for the folder of each link asked about, the places that go on below it.
	goingOn map[string][]placeBelow
}

// placeBelow is a place whose pattern goes on below a folder, and the patterns for the paths from there.
type placeBelow struct {
	*linkPlace
	rests []string
	// isOwn is set when the way there goes through the folder that the pattern names, such as skills, after the last link back
	// up. What lies in a folder that such a link leads to is not there for the agent, whatever its name.
	isOwn bool
}

func (w *walker) newCyclePlaces() cyclePlaces {
	return cyclePlaces{walker: w, goingOn: map[string][]placeBelow{}}
}

// below returns the places that go on below link, in their order, or none when an agent loads nothing by its name
// there. A pattern for any folder counts from the .claude folder that link lies in, since below link the files have shorter
// paths too, and by those the walk saw them. A CLAUDE.md right in .claude is the exception: Claude Code loads it by that path
// also when claudeMdExcludes names the other. around is the path of the last link back up on the way to link.
func (c *cyclePlaces) below(link, around string) []placeBelow {
	found, loadsAny := []placeBelow{}, false
	goingOn := c.goOnBelow(link)
	own := goingOn
	if around != link {
		own = c.goOnBelow(around)
		c.goingOn[around] = own
	}
	for _, place := range goingOn {
		if place.When == whenUsedByHook && !c.holds(*place.linkPlace, link) {
			continue
		}
		rests := slices.DeleteFunc(slices.Clone(place.rests), func(rest string) bool { return rest == place.Pattern })
		if place.Pattern == "**/CLAUDE.md" && baseName(link) == ".claude" {
			rests = []string{"CLAUDE.md"}
		}
		if len(rests) > 0 {
			found = append(found, placeBelow{linkPlace: place.linkPlace, rests: rests, isOwn: isOwnIn(own, place.linkPlace)})
			loadsAny = loadsAny || place.isNamed()
		}
	}
	if !loadsAny {
		return nil
	}
	return found
}

func isOwnIn(places []placeBelow, place *linkPlace) bool {
	at := slices.IndexFunc(places, func(from placeBelow) bool { return from.linkPlace == place })
	return at >= 0 && slices.ContainsFunc(places[at].rests, func(rest string) bool { return !strings.HasPrefix(rest, "*") })
}
