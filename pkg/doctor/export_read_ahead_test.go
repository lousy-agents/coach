package doctor

import (
	"context"
	"fmt"
	"io/fs"
)

// OfferAhead makes one offer to the readers of a run that has not started, of a listing with that many folders, under the
// given ignore patterns. It returns how many were offered, and what the offer spent on matching.
func OfferAhead(ctx context.Context, maxIgnoreSteps, folders int, patterns string) (offered, steps int) {
	w := newWalker(ctx, nil, Limits{MaxDepth: 1, MaxIgnoreSteps: maxIgnoreSteps}, mustBuiltinSpec())
	w.ignore = newIgnoreState(IgnoreInput{GlobalExcludes: []byte(patterns)}, w.contextLive, nil)
	a := w.newReadAhead()
	entries := make([]listedEntry, folders)
	for i := range entries {
		entries[i] = listedEntry{name: fmt.Sprintf("f%06d", i), mode: fs.ModeDir}
	}
	a.offer(walkDir{path: ".", real: "."}, entries)
	return len(a.next), maxIgnoreSteps - a.matchSteps
}
