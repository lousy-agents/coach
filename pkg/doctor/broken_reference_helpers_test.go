package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
)

const brokenReference = "doctor/broken-reference"

// agentsTree is a tree whose AGENTS.md holds content, beside the files in more.
func agentsTree(content string, more fstest.MapFS) fstest.MapFS {
	tree := fstest.MapFS{"AGENTS.md": file(content)}
	for name, file := range more {
		tree[name] = file
	}
	return tree
}

// brokenIn returns the subjects of the broken references doctor finds in tree, in report order.
func brokenIn(tree fstest.MapFS) []string {
	return subjectsOf(runOnce(doctor.Input{FS: tree}), brokenReference)
}
