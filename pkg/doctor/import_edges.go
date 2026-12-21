package doctor

import (
	"slices"
	"strings"
)

// edgeTypeHardImport is the edge type of a Claude @import.
const edgeTypeHardImport = "hard-import"

// importState is what the import checks build: the edges in the order they were followed, the real files already
// reached, the paths Claude Code loads each real file at, and the notices the checks gave.
type importState struct {
	edges   []importEdge
	reached map[string]bool
	// loadedAt lists, for each real file Claude Code loads itself, the paths it loads it at, in path order, and
	// loadedPaths holds every such path.
	loadedAt    map[string][]string
	loadedPaths map[string]bool
	// next gathers the files the hop being followed names, for the hop after it.
	next    []importReach
	cut     bool
	notices []Notice
	noticed map[string]bool
}

// importEdge is one edge with what its finding needs beyond the fact.
type importEdge struct {
	fact          Edge
	fromReal      string
	evidence      RepositoryText
	looksLikePath bool
	// loadedElsewhere marks a too-deep import of a file another route reaches within max_import_hops.
	loadedElsewhere bool
}

// importReach is a real file the import checks read at path, hop imports below an import root.
type importReach struct {
	path, real string
	hop        int
}

// checkImports follows the Claude @imports of the import roots, Claude Code's memory files and the AGENTS.md files it
// reads by default, one hop at a time up to max_import_hops, reading each real file once (docs/doctor/spec.md,
// "Imports"). agents are the admitted agent files in path order.
func (w *walker) checkImports(agents []walkedFile) {
	w.imports = importState{
		reached: map[string]bool{}, loadedAt: map[string][]string{}, loadedPaths: map[string]bool{}, noticed: map[string]bool{},
	}
	defer w.finishImportEdges()
	for level := w.loadedFiles(agents); len(level) > 0; level = w.imports.next {
		if !w.importHop(level) {
			return
		}
	}
}

// importHop follows the imports of the files one hop reached, gathering the next hop's files. It reports false when
// the run must stop.
func (w *walker) importHop(level []importReach) bool {
	w.imports.next = []importReach{}
	for _, reach := range level {
		if !w.importFile(reach) {
			return false
		}
	}
	return true
}

// importFile reads the file reach names and records an edge for each of its imports. It reports false when the run
// must stop.
func (w *walker) importFile(reach importReach) bool {
	text, ok := w.importText(reach.real)
	if !ok {
		return false
	}
	defer w.dropImportTokens(reach.real)
	if text.err != nil || text.tooLarge || w.imports.cut {
		return true
	}
	for _, token := range text.imports.tokens {
		more, ok := w.recordImport(reach, token)
		if !ok || !more {
			return ok
		}
	}
	if text.imports.leftOut {
		w.cutImports(reach.path)
	}
	return true
}

// importFacts returns the edges as facts, in the order they were followed.
func (w *walker) importFacts() []Edge {
	facts := make([]Edge, 0, len(w.imports.edges))
	for _, edge := range w.imports.edges {
		facts = append(facts, edge.fact)
	}
	return facts
}

// loadPathsOf returns the paths besides from at which Claude Code loads the real file real, in path order.
func (w *walker) loadPathsOf(real, from string) []string {
	return slices.DeleteFunc(slices.Clone(w.imports.loadedAt[real]), func(path string) bool { return path == from })
}

func folderOf(real string) string {
	if cut := strings.LastIndexByte(real, '/'); cut >= 0 {
		return real[:cut]
	}
	return "."
}
