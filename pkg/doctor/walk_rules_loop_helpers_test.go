package doctor_test

import "testing/fstest"

// rulesLoopTree links a folder's .claude back to a folder whose rules lead to the first folder again, and reaches it
// from docs/b through a second folder, so docs/b/m/.claude/rules/x.md is a nested rule a harness loads. With
// earlierLink, docs/a reaches the first folder by another way and is searched first (review round 4, R4-H1).
func rulesLoopTree(earlierLink bool) fstest.MapFS {
	tree := fstest.MapFS{
		"node_modules/A/x.md":    {},
		"node_modules/A/.claude": link("../X"),
		"node_modules/X/rules":   link("../A"),
		"node_modules/S/m":       link("../T"),
		"node_modules/T/.claude": link("../X"),
		"docs/b":                 link("../node_modules/S"),
	}
	if earlierLink {
		tree["docs/a"] = link("../node_modules/R")
		tree["node_modules/R/n"] = link("../A")
	}
	return tree
}

// laterFrameTree has one search meet a rules loop twice at the same place on its path: first below a, where the loop
// leads back to a folder on the path, then below b, where it does not (review round 5).
func laterFrameTree() fstest.MapFS {
	return fstest.MapFS{
		"docs/r":                 link("../node_modules/Q"),
		"node_modules/Q/q":       link("../R"),
		"node_modules/R/a":       link("../A"),
		"node_modules/R/b":       link("../T"),
		"node_modules/A/x.md":    {},
		"node_modules/A/.claude": link("../X"),
		"node_modules/X/rules":   link("../A"),
		"node_modules/T/.claude": link("../X"),
	}
}
