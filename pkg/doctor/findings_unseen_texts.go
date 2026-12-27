package doctor

const (
	unseenProblem     = "Doctor did not see everything that Claude Code loads, and a notice in this report says why, so "
	unseenRemediation = "First deal with what that notice names, or raise the limit that it gives for the run, and run doctor again. "
)

// mayLoadTexts are what a finding says of an import that no way the run knows loads, where it may have missed one.
var mayLoadTexts = map[EdgeStatus]findingText{
	EdgeTooDeep: {
		problem:     "Claude Code expands imports only four hops deep, and this one is past that by every way that doctor knows. " + unseenProblem + "a shorter way to this file may be there.",
		remediation: unseenRemediation + "If no shorter way is there, import the file from one fewer hops from the CLAUDE.md that loads it, or move its text into the file that imports it.",
	},
	EdgeAlreadyRead: {
		problem:     "This @import names a file that Claude Code takes for loaded without loading it, since an AGENTS.md of a folder above, which a CLAUDE.md stands in for, leads to it. " + unseenProblem + "another import may load it.",
		remediation: unseenRemediation + "If no other import loads it, import the file from the CLAUDE.md that stands in for the AGENTS.md above.",
	},
}

// statusText is what a finding says of e by its status alone.
func (e importEdge) statusText() findingText {
	if text, found := mayLoadTexts[e.fact.Status]; found && e.mayLoad {
		return text
	}
	return edgeTexts[e.fact.Status]
}

// withUnseenLoad returns text, what a finding says of a path that other text touches, with word of what the run did not see
// where that may load what the path names.
func (e importEdge) withUnseenLoad(text findingText) findingText {
	if !e.mayLoad {
		return text
	}
	return findingText{
		problem:     text.problem + " " + unseenProblem + "something else may load what it names all the same.",
		remediation: unseenRemediation + text.remediation + " If the text only names a file, leave out its @.",
	}
}

// textFor returns what c's finding says of e, and whether that is only likely. An import that would block, in a file that
// Claude Code may not load, only warns, and says why.
func (e importEdge) textFor(c criterion) (text findingText, isUnsure bool) {
	text = edgeText(e)
	if !*c.Blocking || !e.mayBeUnread || e.isSoft() || e.warnsWhereverItIs() {
		return text, e.aside != "" || e.mayLoad
	}
	return findingText{
		problem:     text.problem + " " + unseenProblem + "Claude Code may not load the file that holds this import.",
		remediation: unseenRemediation + text.remediation,
	}, true
}
