package doctor

import (
	"slices"
	"strings"
)

// leaveAliasesOpen marks the imports that start with @/ and may be a path alias, since only the whole tree tells. Each is a
// finding all the same: the tree changes what it says, and whether the file it names may load.
func (w *walker) leaveAliasesOpen() {
	if w.scope == nil {
		return
	}
	for i, edge := range w.imports.edges {
		if name, isAlias := aliasPath(edge); isAlias && !edge.isAlias && strings.Contains(name, "/") {
			w.imports.edges[i].mayBeAlias = true
			w.leaveEdgeOpen(edge, openPlace{path: edge.fact.From, reason: ReasonPathAlias}, edge.fact.Range)
		}
	}
}

// withoutOpenAliases returns the mentions of the file at path but for those that may be a path alias of a web project,
// which aliases does not hold, since only the whole tree tells.
func (w *walker) withoutOpenAliases(path string, mentions []outsideMention, aliases map[string]bool) []outsideMention {
	if w.scope == nil {
		return mentions
	}
	isOpen := func(mention outsideMention) bool {
		return mention.alias != "" && !aliases[mention.alias] && strings.Contains(mention.alias, "/")
	}
	if at := slices.IndexFunc(mentions, isOpen); at >= 0 {
		w.leaveMentionsOpen(path, mentions[at].at)
	}
	return slices.DeleteFunc(mentions, isOpen)
}

func (w *walker) leaveMentionsOpen(path string, at Range) {
	for _, c := range w.spec.Criteria {
		if c.args.brokenMention != nil {
			w.leaveOpen(openPlace{path: path, reason: ReasonPathAlias}, c.ID, at)
		}
	}
}

// leaveEdgeOpen notes at place the rules that find edge as it is.
func (w *walker) leaveEdgeOpen(edge importEdge, place openPlace, at Range) {
	for _, c := range w.spec.Criteria {
		if matches := c.edgeStatuses(); matches != nil && edge.isFoundBy(matches) {
			w.leaveOpen(place, c.ID, at)
		}
	}
}
