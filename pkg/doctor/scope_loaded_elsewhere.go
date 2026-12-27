package doctor

import "slices"

// addNamedContext admits what may stand in for an AGENTS.md that holder names where Claude Code loads nothing for it, since
// only one that Claude Code does not load by itself is left open there.
func (w *walker) addNamedContext(holder importHolder) {
	for _, edge := range holder.edges {
		w.addStandIns(edge.namesForNothing())
	}
}

func (w *walker) addStandIns(files []string) {
	for _, file := range files {
		if _, isAgents := agentsFolder(file); isAgents {
			w.addLoadContext(file)
		}
	}
}

// leaveNamedOpen takes out the edges of text that names a file and loads nothing for it, and notes the rules that find them,
// since a file that the run did not read may load that one. Then a full run says nothing, or only warns (council rounds 35,
// Q1, and 37, Q1).
func (w *walker) leaveNamedOpen() {
	if w.scope == nil {
		return
	}
	w.imports.edges = slices.DeleteFunc(w.imports.edges, w.leaveOpenUntilLoaded)
}

func (w *walker) leaveOpenUntilLoaded(edge importEdge) bool {
	if !edge.changesOnceLoaded() {
		return false
	}
	place := openPlace{path: edge.fact.From, reason: ReasonLoadStatus, fix: edge.openFix()}
	for _, open := range append([]importEdge{edge}, edge.parts...) {
		w.leaveEdgeOpen(open, place, edge.fact.Range)
	}
	w.imports.opened = append(w.imports.opened, edge)
	return true
}

// changesOnceLoaded reports an edge whose finding is another one, or none, once something loads a file that its text names.
func (e importEdge) changesOnceLoaded() bool {
	return !e.anyway.is && len(e.namesForNothing()) > 0
}

// namesForNothing returns the files that the text of e names, though Claude Code loads nothing for it. A path from the root
// with nothing that touches it is a mistake whatever else loads its file.
func (e importEdge) namesForNothing() []string {
	switch {
	case e.aside != "":
		return []string{e.aside}
	case e.cause == causeFromRoot:
		return nil
	case len(e.parts) == 0:
		return e.names
	}
	names := []string{}
	for _, part := range e.parts {
		names = append(names, part.names...)
	}
	return names
}

// The fixes are for an author who may have meant only to name the file, so none asks for an import alone (consensus panel
// rounds 29 and 35).
const (
	openGluedFix   = "Claude Code loads nothing here because a character stands right before the `@`: put a space before it to import the file, or put the path in backticks if you only meant to name it."
	openHTMLFix    = "Claude Code loads nothing here because the path stands in an HTML block: put a blank line above and below it, at the start of a line of its own, to import the file, or put the path in backticks if you only meant to name it."
	openPlaceFix   = "Claude Code loads nothing here because it reads the `:` and what follows as part of the file's name: put a space right after the path to import the file, or put it all in backticks if you only meant to name a place in it."
	openTouchedFix = "Claude Code loads nothing here because it reads the text right after the path as part of the file's name: put a space right after the path to import the file, or put the path in backticks if you only meant to name it."
	openJoinedFix  = "Claude Code loads nothing here because it reads the paths that touch one another as one name: put each `@import` on its own line, or a space before each `@` and one after each path, to import the files, or put a path in backticks if you only meant to name it."
	openLeaveOut   = " Leave out one whose file is not there."
	openJoinedRoot = " Write a path that is one from the repository's root from this file's folder, with one `../` for each folder between this file and the root. Leave out one only when neither folder has its file."
)

// openFix says what to do at the text of e, whether or not a file that the run did not read loads what it names.
func (e importEdge) openFix() string {
	fix := openTouchedFix
	switch {
	case e.fact.Status == EdgeGlued:
		fix = openGluedFix
	case e.fact.Status == EdgeInHTML:
		fix = openHTMLFix
	case e.aside != "":
		fix = openPlaceFix
	case e.isJoined():
		return openJoinedFix + either(e.isFromRoot(), openJoinedRoot, openLeaveOut)
	}
	if e.isFromRoot() {
		fix += asideFromRootRemediation
	}
	return fix
}
