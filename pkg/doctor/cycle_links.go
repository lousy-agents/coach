package doctor

// linksInCycles looks for links to nothing, and links out of the repository, below the links that the walk did not follow
// because each leads to a folder it lies in. The coding agents follow those one time round, and may load by the longer path
// what they do not load by the shorter (Claude Code 2.1.358, Copilot CLI 1.0.129, Codex 0.180.0, Pi 0.73.1).
type linksInCycles struct {
	*walker
	places cyclePlaces
	// strays are the walk's notices of such links, by path.
	strays []Notice
	// done holds each folder looked through for the same places, and seen the links looked at. A link seen before counts as
	// a copy, against max_link_copies, of which left are left.
	done map[cycleView]bool
	seen map[string]bool
	left int
}

// noteLinksInCycles notes each path that such a link gives to one that leads to nothing, where an agent loses a file by it,
// and reports each that leads out of the repository, where an agent loads what is there.
func (w *walker) noteLinksInCycles() {
	if len(w.copies.agentCycles) == 0 {
		return
	}
	look := linksInCycles{
		walker: w, strays: w.strayLinks(), done: map[cycleView]bool{}, seen: map[string]bool{}, left: w.limits.MaxLinkCopies - w.copies.count,
		places: w.newCyclePlaces(),
	}
	if len(look.strays) == 0 {
		return
	}
	for _, link := range w.agentCycles() {
		if !look.lookBelow(link) {
			return
		}
	}
}

// lookBelow returns false when the run must stop, or there are no copies left.
func (c *linksInCycles) lookBelow(link agentCycle) bool {
	places := c.places.below(link.path, link.around)
	view := cycleView{real: link.target, places: c.places.key(link.path, link.path, places)}
	if len(places) == 0 || c.done[view] {
		return c.tick()
	}
	c.done[view] = true
	return c.lookThrough(link.path, link.target, places)
}

func (c *linksInCycles) lookThrough(link, real string, places []placeBelow) bool {
	for _, stray := range c.straysBelow(real) {
		if !c.tick() {
			return false
		}
		if c.seen[stray.Path] {
			c.left--
		}
		c.seen[stray.Path] = true
		if c.left < 0 {
			c.noteCopiesCut(link)
			return false
		}
		if from := below(stray.Path, real); isDeadLink(stray) {
			c.noteDeadIn(places, link, from, stray.Path)
		} else {
			c.noteOutsideIn(places, link, from, stray.Detail.Reason)
		}
	}
	return true
}
