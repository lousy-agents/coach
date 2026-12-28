package noshow

import (
	"context"
	"fmt"
	"io/fs"
)

// OfferAhead makes one offer to the readers of a run that has not started, of a listing with that many folders, under the
// patterns of in and of the .gitignore files on the way there. It returns how many were offered, and what the offer spent on
// matching.
func OfferAhead(ctx context.Context, maxIgnoreSteps, folders int, in IgnoreInput, gitignores ...string) (offered, steps int) {
	w := newWalker(ctx, nil, Limits{MaxDepth: 1, MaxIgnoreSteps: maxIgnoreSteps}, mustBuiltinSpec())
	w.ignore = newIgnoreState(in, w.contextLive, nil)
	var inTree ignoreFrames
	for _, text := range gitignores {
		inTree = inTree.withList(ignoreList{ignoreRules: parseIgnoreFile(ignoreFileName, []byte(text), w.contextLive)})
	}
	a := w.newReadAhead()
	entries := make([]listedEntry, folders)
	for i := range entries {
		entries[i] = listedEntry{name: fmt.Sprintf("f%06d", i), mode: fs.ModeDir}
	}
	a.offer(walkDir{path: ".", real: ".", ignore: inTree}, entries)
	return len(a.next), maxIgnoreSteps - a.matchSteps
}
