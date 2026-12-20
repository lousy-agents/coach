package doctor_test

import (
	"fmt"
	"math/rand/v2"
	"testing/fstest"
)

// completeGroupTree links docs/x to node_modules/G, whose link a leads into a group of m folders that each link to
// all the others; F0 holds a real subfolder, and, with agent, an AGENTS.md (review round 6, R6-H1).
func completeGroupTree(m int, agent bool) fstest.MapFS {
	tree := fstest.MapFS{
		"docs/x": link("../node_modules/G"), "node_modules/G/a": link("../F0"), "node_modules/F0/zz/k": {},
	}
	for i := range m {
		addGroupLinks(tree, i, m)
	}
	return withGroupAgentFile(tree, "node_modules/F0/AGENTS.md", agent)
}

// addGroupLinks links group folder F<from> to every other of the m folders.
func addGroupLinks(tree fstest.MapFS, from, m int) {
	for to := range m {
		if to != from {
			tree[fmt.Sprintf("node_modules/F%d/l%02d", from, to)] = link(fmt.Sprintf("../F%d", to))
		}
	}
}

// randomGroupTree links docs/x into a group of n folders that each hold k links to folders of the group picked from
// seed; G holds a real subfolder, and, with agent, F0 an AGENTS.md (review round 6, R6-H1).
func randomGroupTree(n, k int, seed uint64, agent bool) fstest.MapFS {
	random := rand.New(rand.NewPCG(seed, seed))
	tree := fstest.MapFS{
		"docs/x": link("../node_modules/G"), "node_modules/G/s/k": {}, "node_modules/G/a": link("../F0"),
	}
	for i := range n * k {
		tree[fmt.Sprintf("node_modules/F%d/l%d", i/k, i%k)] = link(fmt.Sprintf("../F%d", random.IntN(n)))
	}
	return withGroupAgentFile(tree, "node_modules/F0/zz/AGENTS.md", agent)
}

// subfolderLinkFarm is siblingLinkFarm(n) with a real subfolder in d0, holding an AGENTS.md with agent.
func subfolderLinkFarm(n int, agent bool) fstest.MapFS {
	tree := siblingLinkFarm(n)
	tree["d0/sub/k"] = &fstest.MapFile{}
	return withGroupAgentFile(tree, "d0/sub/AGENTS.md", agent)
}

func withGroupAgentFile(tree fstest.MapFS, at string, agent bool) fstest.MapFS {
	if agent {
		tree[at] = &fstest.MapFile{}
	}
	return tree
}

// backLinkFolderTree links paths folders to node_modules/f, which holds an AGENTS.md and links links back to itself.
func backLinkFolderTree(paths, links int) fstest.MapFS {
	tree := fstest.MapFS{"node_modules/f/AGENTS.md": {}}
	for i := range paths {
		tree[fmt.Sprintf("docs/l%03d", i)] = link("../node_modules/f")
	}
	for i := range links {
		tree[fmt.Sprintf("node_modules/f/b%05d", i)] = link(".")
	}
	return tree
}
