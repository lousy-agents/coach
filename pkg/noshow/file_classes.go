package noshow

import (
	"slices"
	"strings"
)

// fileClasses is the admitted files sorted and classified once, after the walk, so the checks, the rules and the facts
// each read the lists instead of asking the spec about every file again (review round 1, L11).
type fileClasses struct {
	// sorted holds the admitted files in UTF-8 byte order of their paths, which is not the order a depth-first walk
	// meets them: "a-c" sorts before "a/b" (DR-3, AC-2.6).
	sorted []walkedFile
	// agents holds the agent files among them, in the same order.
	agents []walkedFile
	// inUse holds the harnesses that own at least one admitted file; shared and no harness put none in use
	// (docs/noshow/spec.md, "When a harness is in use").
	inUse map[string]bool
}

// compareWalked orders files by path, in UTF-8 byte order.
func compareWalked(a, b walkedFile) int { return strings.Compare(a.path, b.path) }

// classification returns the admitted files' classes, building them the first time. The walk admits no file after
// it ends, so they never change.
func (w *walker) classification() *fileClasses {
	if w.classified != nil {
		return w.classified
	}
	classes := &fileClasses{sorted: slices.Clone(w.files), inUse: map[string]bool{}}
	slices.SortFunc(classes.sorted, compareWalked)
	for _, file := range classes.sorted {
		if w.spec.isAgentFile(file.path) {
			classes.agents = append(classes.agents, file)
		}
		if owner := w.spec.harnessOf(file.path); owner != "" && owner != sharedHarness {
			classes.inUse[owner] = true
		}
	}
	w.classified = classes
	return classes
}
