package noshow

import "strings"

// edgeTypeHardImport is the edge type of a Claude @import.
const edgeTypeHardImport = "hard-import"

// importEdge is one edge with what its finding needs beyond the fact.
type importEdge struct {
	fact     Edge
	fromReal string
	evidence RepositoryText
	sureness importSureness
	hidden   bool
	// name is the path the import names, without punctuation after it, and isAlias marks one that is likely a path alias.
	name    string
	isAlias bool
	// mayBeAlias marks one that a scoped run cannot tell from a path alias.
	mayBeAlias bool
	// cause says why an import whose status is missing-target loads nothing, when its file is not what is missing.
	cause importCause
	// names are the files that the text names though it loads none of them, since other text touches the path, and parts the
	// edges that the paths would have one by one when several touch. anyway says that something else loads the files.
	names  []string
	parts  []importEdge
	anyway loadedAnyway
	// aside is the file that the text of an edge names which is no import to Claude Code, or not meant as one: one with a
	// status such as glued, or one with a line number after its path. It is empty for any other.
	aside string
	// failure is the notice a target gets that the run could not look at.
	failure Notice
	// tooDeep is the status an import past max_import_hops would have nearer, and loadedElsewhere marks one of a file that
	// Claude Code loads all the same.
	tooDeep         EdgeStatus
	loadedElsewhere bool
	// isPastHops marks an import that Claude Code surely does not come to, whatever it names.
	isPastHops bool
	// mayLoad marks one that no way the run knows loads, or whose text names a file that none does, where it may have missed
	// one.
	mayLoad bool
	// mayBeUnread marks one in a file that Claude Code may not load, for all that the run saw.
	mayBeUnread bool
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
	file := &w.imports.files[w.imports.reached[reach.real]]
	file.firstEdge = len(w.imports.edges)
	defer func() { w.imports.files[w.imports.reached[reach.real]].endEdge = len(w.imports.edges) }()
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
