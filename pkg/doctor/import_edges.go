package doctor

import "strings"

// edgeTypeHardImport is the edge type of a Claude @import.
const edgeTypeHardImport = "hard-import"

// importState is what the import checks build: the edges in the order they were followed, the real files reached, and
// the notices the checks gave.
type importState struct {
	edges []importEdge
	// files are the real files reached, in the order they are read, and reached is where each stands in it.
	files   []importReach
	reached map[string]int
	// loadedAt lists, for each real file Claude Code loads itself, the paths it loads it at, in path order, and
	// loadedPaths holds every such path.
	loadedAt    map[string][]string
	loadedPaths map[string]bool
	cut         bool
	notices     []Notice
	noticed     map[string]bool
}

// importEdge is one edge with what its finding needs beyond the fact.
type importEdge struct {
	fact     Edge
	fromReal string
	evidence RepositoryText
	sureness importSureness
	hidden   bool
	// cause says why an import whose status is missing-target loads nothing, when its file is not what is missing.
	cause importCause
	// failure is the notice a target gets that the run could not look at.
	failure Notice
	// tooDeep is the status an import past max_import_hops would have nearer, and loadedElsewhere marks one of a file that
	// Claude Code loads all the same.
	tooDeep         EdgeStatus
	loadedElsewhere bool
}

// importReach is a real file the import checks read at path, hop imports below an import root by the shortest way.
type importReach struct {
	path, real string
	hop        int
}

// checkImports follows the Claude @imports of the import roots, Claude Code's memory files and the AGENTS.md files it
// reads by default, up to max_import_hops, reading each real file once, the nearest first, so that max_edges leaves out
// the farthest (docs/doctor/spec.md, "Imports"). Claude Code goes another way through them, which placeImports then
// follows. agents are the admitted agent files in path order.
func (w *walker) checkImports(agents []walkedFile) {
	w.imports = importState{
		reached: map[string]int{}, loadedAt: map[string][]string{}, loadedPaths: map[string]bool{}, noticed: map[string]bool{},
	}
	w.reachLoadedFiles(agents)
	for i := 0; i < len(w.imports.files) && w.importFile(w.imports.files[i]); i++ {
	}
	w.placeImports()
	w.finishImportEdges()
}

// reach queues real, unless it is reached already, to be read at path.
func (s *importState) reach(path, real string, hop int) {
	if _, reached := s.reached[real]; !reached {
		s.reached[real] = len(s.files)
		s.files = append(s.files, importReach{path: path, real: real, hop: hop})
	}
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

func folderOf(real string) string {
	if cut := strings.LastIndexByte(real, '/'); cut >= 0 {
		return real[:cut]
	}
	return "."
}
