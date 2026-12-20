package doctor

import "strings"

// unnamed is a path segment no tree holds, which stands for any folder name in agentContext.
const unnamed = "\x00"

// agentContexts works out agent contexts for the copies through links. The anchors are built once per run, and a
// child's context is worked out from its parent's once per name, so a copy pays for a context in a map lookup, not
// in a pass over every catalog path (review round 2, R2-M10, DR-23).
type agentContexts struct {
	anchors  []string
	children map[contextKey]string
	paths    map[string]string
}

type contextKey struct {
	parent string
	name   string
}

func newAgentContexts(spec specData) agentContexts {
	return agentContexts{anchors: spec.anchorPaths(), children: map[contextKey]string{}, paths: map[string]string{}}
}

// of returns the context of dir, for a link the walk met at dir, working it out from its folder's.
func (c agentContexts) of(dir string) string {
	if cut := strings.LastIndex(dir, "/"); cut >= 0 {
		return c.child(c.folder(dir[:cut]), dir[cut+1:])
	}
	return contextFor(c.anchors, dir)
}

// folder is of for a folder that holds links, kept so its links share it.
func (c agentContexts) folder(dir string) string {
	if context, found := c.paths[dir]; found {
		return context
	}
	context := c.of(dir)
	c.paths[dir] = context
	return context
}

// child returns the context of a folder named name inside a folder whose context is parent. It equals the context of
// the full path, because a context keeps every fact about its folder the agent-file test can see.
func (c agentContexts) child(parent, name string) string {
	key := contextKey{parent: parent, name: name}
	if context, found := c.children[key]; found {
		return context
	}
	context := contextFor(c.anchors, parent+"/"+name)
	c.children[key] = context
	return context
}
