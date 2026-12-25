package doctor

import (
	"slices"
	"strings"
)

// heldReferences holds the references of files read before their turn. The import checks read the files Claude Code
// loads hop by hop, while max_references counts file by file in path order, so what they find waits.
type heldReferences struct {
	byFile map[string][]reference
	count  int
	// onHold, when a spec sets it, hears how many references are held.
	onHold func(count int)
}

func (h *heldReferences) add(real string, references []reference) {
	if len(references) == 0 {
		return
	}
	if h.byFile == nil {
		h.byFile = map[string][]reference{}
	}
	h.byFile[real] = references
	h.count += len(references)
	if h.onHold != nil {
		h.onHold(h.count)
	}
}

func (h *heldReferences) take(real string) []reference {
	references := h.byFile[real]
	delete(h.byFile, real)
	h.count -= len(references)
	return references
}

// trim drops the references that lie past limit when the files held are counted in the order of pathOf, but for the
// first of them, which tells the check that the limit was passed. Files still to be read can only come before some of
// them, so none it drops would be checked.
func (h *heldReferences) trim(limit int, pathOf func(real string) string) {
	files := make([]string, 0, len(h.byFile))
	for real := range h.byFile {
		files = append(files, real)
	}
	slices.SortFunc(files, func(a, b string) int { return strings.Compare(pathOf(a), pathOf(b)) })
	h.count = 0
	for _, real := range files {
		room := limit - h.count
		switch held := h.byFile[real]; {
		case room < 0:
			delete(h.byFile, real)
		case len(held)-1 > room:
			h.byFile[real] = slices.Clone(held[:room+1])
			h.count += room + 1
		default:
			h.count += len(held)
		}
	}
}
