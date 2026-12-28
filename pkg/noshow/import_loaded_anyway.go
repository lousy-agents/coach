package noshow

// loadedAnyway says that a file which an edge names, and which its text keeps from loading, is loaded by something else: by the
// imports at places, or by itself when there is none.
type loadedAnyway struct {
	is     bool
	places []Location
}

// withoutLoaded returns edge without the paths in its text that something else loads, once the run knows what Claude Code
// loads. One left of several is an edge of its own; when none is left, the edge stays and says so (council round 37). A path from
// the root with nothing that touches it blocks all the same.
func (w *walker) withoutLoaded(edge importEdge, order importOrder) importEdge {
	if len(edge.parts) == 0 {
		edge.anyway.is = edge.cause != causeFromRoot && w.areLoaded(edge.names, order)
		return edge
	}
	left, names := []importEdge{}, []string{}
	for _, part := range edge.parts {
		if w.areLoaded(part.namesForNothing(), order) {
			names = append(names, part.namesForNothing()...)
			continue
		}
		left = append(left, part)
	}
	switch len(left) {
	case 0:
		edge.parts, edge.names, edge.anyway.is = left, names, true
		return edge
	case 1:
		return left[0]
	}
	return edge.withParts(left)
}

func (w *walker) areLoaded(files []string, order importOrder) bool {
	for _, file := range files {
		if !w.isLoaded(file, order) {
			return false
		}
	}
	return len(files) > 0
}

var (
	loadedByImportText = findingText{
		problem:     loadedAnywayProblem + "the first of the related locations is an import that loads it.",
		remediation: loadedAnywayRemediation,
	}
	loadedByItselfText = findingText{
		problem:     loadedAnywayProblem + "Claude Code loads it by itself, as it does a CLAUDE.md or a rule.",
		remediation: loadedAnywayRemediation,
	}
)

// joinedLoadedText says of several paths that touch one another what the other texts say of one.
var joinedLoadedText = findingText{
	problem: "Claude Code reads the @paths that touch here as one name, so it loads nothing for any of them. The files they name are loaded all the same: " +
		"each of the related locations is an import that loads one of them, and Claude Code loads any other by itself, as it does a CLAUDE.md or a rule.",
	remediation: "If the text only names the files, leave out each @, or put each path in a code span. If it is meant to load them, put each @import on its own line, so that the files stay loaded when nothing else loads them.",
}

const (
	loadedAnywayProblem     = "This @import loads nothing, since Claude Code reads the text right after its path as part of the file's name. What it names is loaded all the same: "
	loadedAnywayRemediation = "If the text only names the file, leave out the @, or put the path in a code span. If it is meant to load the file, put it on a line of its own, with white space right after the path, so that the file stays loaded when nothing else loads it."
)

func (e importEdge) loadedAnywayText() findingText {
	text := loadedByItselfText
	switch {
	case len(e.names) > 1:
		text = joinedLoadedText
	case len(e.anyway.places) > 0:
		text = loadedByImportText
	}
	return e.withRootAdvice(text)
}
