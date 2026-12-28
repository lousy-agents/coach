package noshow

import (
	"maps"
	"slices"
	"strings"
)

// agentCycle is a path, at which an agent may look for files, of a link that leads to target, a folder that the link lies in,
// or of a link behind such a one.
type agentCycle struct {
	path, target string
	// first is the path of the link back up that the way there starts with, and entered holds the links on the way, by the
	// paths at which they are read.
	first   string
	entered []string
	// around is the path of the last link on the way that leads back up.
	around string
}

// agentCycles returns the links that lead to a folder they lie in, by each path at which an agent may look for files, and the
// links to other folders behind them, in byte order of their paths.
func (w *walker) agentCycles() []agentCycle {
	if !w.copies.cyclesFollowed && len(w.copies.agentCycles) > 0 {
		w.copies.cyclesFollowed = true
		links := sortedCycles(w.copies.agentCycles)
		chains := cycleChains{walker: w, places: w.newCyclePlaces(), done: map[cycleView]bool{}, left: w.limits.MaxLinkCopies - w.copies.count}
		w.copies.agentCycles = sortedCycles(append(links, chains.follow(links)...))
	}
	return w.copies.agentCycles
}

// sortedCycles returns links in byte order of their paths, each path once.
func sortedCycles(links []agentCycle) []agentCycle {
	sorted := slices.SortedStableFunc(slices.Values(links), func(a, b agentCycle) int { return strings.Compare(a.path, b.path) })
	return slices.CompactFunc(sorted, func(a, b agentCycle) bool { return a.path == b.path })
}

// linksBelow returns the links to folders that the walk met below folder.
func (c *cycleChains) linksBelow(folder string) []dirLink {
	if c.links == nil {
		c.links = slices.Clone(c.dirLinks)
		for _, real := range slices.Sorted(maps.Keys(c.copies.cycles)) {
			c.links = append(c.links, dirLink{path: real, target: c.resolved[real].real})
		}
		slices.SortFunc(c.links, func(a, b dirLink) int { return strings.Compare(a.path, b.path) })
	}
	return partBelow(c.links, folder, func(link dirLink) string { return link.path })
}

// partBelow returns those of items, which are in byte order of their paths, that lie below folder.
func partBelow[T any](items []T, folder string, pathOf func(T) string) []T {
	if folder == "." {
		return items
	}
	first, _ := slices.BinarySearchFunc(items, folder+"/", func(item T, start string) int { return strings.Compare(pathOf(item), start) })
	end := first
	for end < len(items) && isBelow(pathOf(items[end]), folder) {
		end++
	}
	return items[first:end]
}

func isAtOrBelow(path, folder string) bool {
	return path == folder || folder == "." || isBelow(path, folder)
}
