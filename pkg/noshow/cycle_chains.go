package noshow

import "slices"

// maxPathBytes is how long a path Linux takes, its PATH_MAX.
const maxPathBytes = 4096

// cycleChains follows the links behind links that lead back up. An agent that looks at any depth goes on through those: with
// pkg/.claude/rules/up leading to pkg, a link pkg/docs brings what it leads to among the rules (Claude Code 2.1.358).
type cycleChains struct {
	*walker
	places cyclePlaces
	// links are the links to folders that the walk met, by path, built when the first one is looked for.
	links []dirLink
	done  map[cycleView]bool
	// left is how many more links may be looked at, against max_link_copies.
	left int
}

// follow returns the links behind links through which an agent finds what it does not find without them.
func (c *cycleChains) follow(links []agentCycle) []agentCycle {
	found := []agentCycle{}
	for queue := slices.Clone(links); len(queue) > 0 && c.tick(); queue = queue[1:] {
		next, ok := c.behind(queue[0])
		if !ok {
			break
		}
		found, queue = append(found, next...), append(queue, next...)
	}
	return found
}

// behind returns the links behind link, none of them one that the way there came through, and false when there are no copies
// left. A way through more than maxLinkHops links, or longer than maxPathBytes, ends, as Linux opens no file by one.
func (c *cycleChains) behind(link agentCycle) ([]agentCycle, bool) {
	places := c.places.below(link.path, link.around)
	view := cycleView{real: link.target, places: c.places.key(link.path, link.first, places)}
	if !slices.ContainsFunc(places, placeBelow.goesOn) || link.target == "." && !slices.ContainsFunc(places, placeBelow.dependsOnWay) ||
		c.done[view] || len(link.entered) >= maxLinkHops {
		return nil, true
	}
	c.done[view] = true
	found := []agentCycle{}
	for _, behind := range c.linksBelow(link.target) {
		if c.left--; c.left < 0 {
			c.noteCopiesCut(link.path)
			return nil, false
		}
		path := link.path + "/" + below(behind.path, link.target)
		if len(path) > maxPathBytes || slices.Contains(link.entered, behind.path) {
			continue
		}
		next := link.goOn(path, behind)
		there := c.places.below(path, next.around)
		if len(there) > 0 && (!isAtOrBelow(behind.target, link.target) || addsPlaces(there, places, below(behind.target, link.target))) {
			found = append(found, next)
		}
	}
	return found, true
}

// goOn returns the link behind, which the way through link comes to at path.
func (link agentCycle) goOn(path string, behind dirLink) agentCycle {
	next := agentCycle{path: path, target: behind.target, first: link.first, entered: append(slices.Clone(link.entered), behind.path), around: link.around}
	if isAtOrBelow(behind.path, behind.target) {
		next.around = path
	}
	return next
}

// addsPlaces reports whether an agent looks for something by way of a link, at there, that it does not look for in the same
// folder without the link, at folder below a link at places.
func addsPlaces(there, places []placeBelow, folder string) bool {
	return slices.ContainsFunc(there, func(at placeBelow) bool {
		return at.isNamed() && (at.dependsOnWay() || !slices.ContainsFunc(places, func(from placeBelow) bool {
			return from.linkPlace == at.linkPlace && isPartOf(at.rests, from.restsAfter(folder))
		}))
	})
}

func isPartOf(some, all []string) bool {
	return !slices.ContainsFunc(some, func(one string) bool { return !slices.Contains(all, one) })
}
