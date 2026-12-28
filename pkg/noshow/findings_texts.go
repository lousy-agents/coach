package noshow

import "strings"

// findingText is what a finding says is wrong and what to do about it, in fixed words: repository text goes only in
// subject and evidence, where it is marked as data (DR-15).
type findingText struct {
	problem, remediation string
}

var edgeTexts = map[EdgeStatus]findingText{
	EdgeMissingTarget: {
		problem:     "This @import names a file that does not exist in the repository, so Claude Code loads nothing for it.",
		remediation: "If it is meant to load instructions, change it to name the file that holds them; a relative path is read from the folder of the file that holds the import. Do not create a file only to clear this finding.",
	},
	EdgeNotRegular: {
		problem:     "This @import names a directory or a special file, which Claude Code does not load as instructions.",
		remediation: "Import a file instead, such as one inside the directory.",
	},
	EdgeNotText: {
		problem:     "This @import names a file whose extension Claude Code does not load as text, so it loads nothing for it.",
		remediation: "Import a text file instead, such as a Markdown file that says what the agent needs to know about this one.",
	},
	EdgeTooLarge: {
		problem:     "This @import names a file larger than max_file_bytes, which noshow does not read, so nothing checks what Claude Code loads from it.",
		remediation: "Split the file into smaller files and import those, or raise Limits.MaxFileBytes for the run.",
	},
	EdgeAlreadyRead: {
		problem:     "This @import names a file that Claude Code never loads, although it is there. Claude Code 2.1.358 goes through an AGENTS.md of a folder above and the files it imports, takes them all for loaded, and then leaves that AGENTS.md out, since a CLAUDE.md stands in for it. This file is one of them.",
		remediation: "Import the file from the CLAUDE.md that stands in for the AGENTS.md above. If it is a file that the AGENTS.md imports, you can take that import out instead.",
	},
	EdgeUnreadable: {
		problem:     "This @import names a path noshow could not look at or read, so nothing checks what Claude Code loads from it.",
		remediation: "Make the file readable, or check the run's notices for why it could not be read.",
	},
	EdgeTooDeep: {
		problem:     "Claude Code expands imports only four hops deep, so it does not load this file.",
		remediation: "Import it from a file fewer hops from the CLAUDE.md that loads it, or move its text into the file that imports it.",
	},
	EdgeGlued: {
		problem:     "This @ stands right after another character, such as a quote, a bracket or a letter of a script without spaces. The path is that of a file in the repository, but Claude Code reads an @import only at the start of a line, after white space or after a mark of Markdown, so it loads nothing for it.",
		remediation: "If the file is meant to be loaded, put a space before the @ and one after the path. If it is only named, leave out the @, or put the path in a code span.",
	},
	EdgeInHTML: {
		problem:     "This @path stands in an HTML block, which starts at a line with a tag, such as <rules> or </rules>, and goes on to the next blank line. The path is that of a file in the repository, but Claude Code reads no @import in such a block, so it loads nothing for it.",
		remediation: "If the file is meant to be loaded, put the @import on a line of its own, at the start of the line or indented as little as the first tag of the block, since four spaces make it code, and put a blank line above it, such as after the opening tag, and one below it, such as before the closing tag. If it is only named, leave out the @, or put the path in a code span.",
	},
	EdgeHome: {
		problem:     "This @import names a file in the home folder, outside the repository: Claude Code loads it only after a one-time approval in an interactive session, and another clone may not have it.",
		remediation: "Move the file into the repository and import it by a relative path, or keep the import if every user is meant to supply their own copy.",
	},
	EdgeAbsolute: {
		problem:     "This @import names an absolute path, outside the repository: Claude Code loads it only after a one-time approval in an interactive session, and another clone or machine may not have it.",
		remediation: "Move the file into the repository and import it by a relative path. If this is a path alias, such as @/ in a web project, or not an import, put it in a code span whose backticks touch it. To load a repository file, use a relative path.",
	},
	EdgePathTraversal: {
		problem:     "This @import's .. segments rise above the repository's root: Claude Code loads the file only after a one-time approval in an interactive session, and another clone may not have it.",
		remediation: "Move the file into the repository and import it by a path that stays inside it.",
	},
	EdgeSymlinkOutside: {
		problem:     "This @import reaches a file outside the repository through a symbolic link: Claude Code loads it only after a one-time approval in an interactive session, and another clone may not have it.",
		remediation: "Copy the file into the repository, or keep the link if the shared file outside it is intended.",
	},
}

const (
	pastHopsProblem     = " Claude Code expands imports only four hops deep, so it loads nothing for this one, approved or not."
	pastHopsRemediation = "Move the file into the repository and import it by a relative path, from a file fewer hops from the CLAUDE.md that loads it."
)

// pastHopsTexts say of an import past the last hop that leads outside the repository, which nobody is asked to approve.
var pastHopsTexts = map[EdgeStatus]findingText{
	EdgeHome: {
		problem:     "This @import names a file in the home folder, outside the repository." + pastHopsProblem,
		remediation: pastHopsRemediation + " If every user is meant to supply their own copy, keep the path and only import it from such a file.",
	},
	EdgeAbsolute: {
		problem:     "This @import names an absolute path, outside the repository." + pastHopsProblem,
		remediation: pastHopsRemediation + " If this is a path alias, such as @/ in a web project, or not an import, put it in a code span whose backticks touch it.",
	},
	EdgePathTraversal: {
		problem:     "This @import's .. segments rise above the repository's root." + pastHopsProblem,
		remediation: pastHopsRemediation,
	},
	EdgeSymlinkOutside: {
		problem:     "This @import reaches a file outside the repository through a symbolic link." + pastHopsProblem,
		remediation: pastHopsRemediation + " If the shared file outside it is intended, keep the link and only import it from such a file.",
	},
}

// These say why an import whose file is missing, or that names one Claude Code cannot load, loads nothing when the way it
// is written is what stops it (consensus panel rounds 22 to 24): the problem says why, and the remediation only what to do.
var causeTexts = map[importCause]findingText{
	causeMarks: {
		problem:     "The file is there, but Claude Code reads the punctuation right after this @import as part of the file's name, so it loads nothing. Claude Code drops trailing punctuation only after a name that ends in .md, and letters such as 's and marks such as 。 break the name even then.",
		remediation: "To load it, put the import on its own line, or put a space right after the path.",
	},
	causeTextAfter: {
		problem:     "The file is there, but Claude Code reads the text right after this @import as part of the file's name, so it loads nothing. A path ends only at white space, and marks such as 。 or a quote, and letters of any script, do not end it.",
		remediation: "To load it, put the import on its own line, or put a space right after the path.",
	},
	causeJoined: {
		problem:     "Claude Code reads this @path and the one that touches it as one name, so it loads nothing for either. A path ends only at white space.",
		remediation: "To load both files, put each @import on its own line, or put a space before each @ and one after each path. Leave out one whose file is not there.",
	},
	causeMissingAndMarks: {
		problem:     edgeTexts[EdgeMissingTarget].problem,
		remediation: edgeTexts[EdgeMissingTarget].remediation + spaceAfterRemediation,
	},
	causeFromRoot: fromRootText,
	causeFromRootAndMarks: {
		problem:     fromRootText.problem,
		remediation: fromRootText.remediation + spaceAfterRemediation,
	},
	causeFromRootAndJoined: {
		problem:     fromRootText.problem + " It also reads the path that touches this one as part of the name.",
		remediation: "Write each path from this file's folder, with one `../` for each folder between this file and the root, and put each @import on its own line, or put a space before each @ and one after each path. Leave out one only when neither folder has its file.",
	},
	causeMissingAndJoined: {
		problem:     edgeTexts[EdgeMissingTarget].problem,
		remediation: edgeTexts[EdgeMissingTarget].remediation + " Put a space before the @ and one after the path too, since Claude Code reads the paths that touch here as one name.",
	},
	causeIgnored: ignoredText,
	causeIgnoredAndMarks: {
		problem:     ignoredText.problem,
		remediation: ignoredText.remediation + spaceAfterRemediation,
	},
	causeUndecided: undecidedText,
	causeUndecidedAndMarks: {
		problem:     undecidedText.problem,
		remediation: undecidedText.remediation + spaceAfterRemediation,
	},
	causeInSubmodule: submoduleText,
	causeInSubmoduleAndMarks: {
		problem:     submoduleText.problem,
		remediation: submoduleText.remediation + spaceAfterRemediation,
	},
	causeOutsideAndMarks: {
		problem:     "This @import names a file outside the repository, and Claude Code reads the punctuation right after it as part of the file's name, so it loads nothing.",
		remediation: strings.TrimSpace(spaceAfterRemediation),
	},
	causeBackslash: {
		problem:     "Claude Code ends an @import's path at a backslash, so it loads nothing for this one.",
		remediation: "Write / between folders, on Windows too; a backslash belongs only before a space in a name. If the file's own name holds a backslash, rename it.",
	},
	causeMissingAndNoText: {
		problem:     "This @import names a file whose extension Claude Code does not load as text, and no file has that name, so it loads nothing for it.",
		remediation: "If it is meant to load instructions, change it to name a text file that holds them, such as a Markdown file. Do not create a file only to clear this finding.",
	},
}

// spaceAfterRemediation goes on the remediation of an import whose path has a mark after it that is not all that is wrong.
const spaceAfterRemediation = " Put a space right after the path too, before any mark or other text."

// fromRootText is what a finding says of an import written from the root in a file of a folder below it (consensus panel
// round 25, Q3). It names no path that would work, since a finding's words copy nothing from the tree.
var fromRootText = findingText{
	problem:     "Claude Code reads this @import's path from this file's folder, where it names nothing, so it loads nothing; the file exists from the repository's root.",
	remediation: "Write the path from this file's folder, with one `../` for each folder between this file and the root.",
}

// placeInFileText is what a finding says of a path with a line number or a name after it.
var placeInFileText = findingText{
	problem:     "The file is there, but Claude Code reads the colon right after this @import's path and what follows it, such as a line number or a function's name, as part of the file's name, so it loads nothing.",
	remediation: "If the file is meant to be loaded, put a space right after the path: Claude Code loads whole files. If the text only points at a place in the file, leave out the @, or put it in a code span.",
}

// asideFromRootRemediation goes on the remediation of an edge with an aside whose path is written from the root.
const asideFromRootRemediation = " To load it, write the path from this file's folder too, with one `../` for each folder between this file and the root."

// ignoredText is what a finding says of an import of a missing file that git ignores (the maintainer, 2026-12-27).
var ignoredText = findingText{
	problem:     "This @import names a file that is not there and that git ignores, so Claude Code loads nothing for it here, and no other clone has the file unless someone adds it there.",
	remediation: "If everyone needs these instructions, keep them in a file that git tracks, and import that. If each person is meant to supply their own, the import can stay. Do not create a file only to clear this finding.",
}

// undecidedText is what a finding says of an import of a missing file where the run could not find out whether git ignores
// it, which leaves the run incomplete.
var undecidedText = findingText{
	problem:     "This @import names a file that is not there, so Claude Code loads nothing for it here. Noshow could not tell whether git ignores the file, and a notice in this report says why.",
	remediation: "Check with `git check-ignore`. If git ignores the file and each person is meant to supply their own, the import can stay. Otherwise change it to name the file that holds the instructions. Do not create a file only to clear this finding.",
}

// submoduleText is what a finding says of an import of a missing file in a git submodule that is not checked out (consensus
// panel rounds 29, Q4, and 32, Q1).
var submoduleText = findingText{
	problem:     "This @import names a file in a git submodule that is not checked out: its folder is empty or not there, so Claude Code loads nothing for the import here.",
	remediation: checkOutRemediation + "import a file outside it. Do not create a file only to clear this finding.",
}

// checkOutRemediation opens the remediation of what is missing from a submodule that is not checked out.
const checkOutRemediation = "Check out the submodule, with `git submodule update --init --recursive` or with `submodules: recursive` for actions/checkout, or "

// aliasText is what a finding says of an import that starts with @/ and is likely a path alias.
var aliasText = findingText{
	problem:     "This is likely a path alias, such as @/ in a web project, since the repository holds the rest of its path, but Claude Code reads it as an @import of an absolute path outside the repository, so it does not load the file.",
	remediation: "If it is a path alias or an example, put it in a code span whose backticks touch it; Claude Code reads no import there. To load the file, import it by a relative path.",
}

// edgeText returns what edge's finding says. An import past the last hop that something else would stop nearer says both,
// so that one fix is enough, and so does one outside the repository with punctuation after it.
func edgeText(edge importEdge) findingText {
	switch {
	case edge.isAlias:
		return aliasText
	case edge.aside != "":
		return edge.asideText()
	case edge.anyway.is && edge.tooDeep == "":
		return edge.loadedAnywayText()
	}
	text := edge.statusText()
	pastHops, isOutside := pastHopsTexts[edge.fact.Status]
	if isOutside = isOutside && edge.isPastHops; isOutside {
		text = pastHops
	}
	other, found := causeTexts[edge.cause]
	if !found {
		other, found = edgeTexts[EdgeMissingTarget], edge.tooDeep == EdgeMissingTarget
	}
	switch {
	case found && edge.tooDeep != "":
		other.remediation = edge.tooDeepRemediation(other.remediation)
		text = findingText{problem: text.problem + " " + other.problem, remediation: text.remediation + " " + other.remediation}
	case edge.cause == causeOutsideAndMarks && isOutside:
		text.problem += " It also reads the punctuation right after the path as part of the file's name."
		text.remediation += " " + other.remediation
	case edge.cause == causeOutsideAndMarks:
		text = findingText{problem: other.problem, remediation: text.remediation + " " + other.remediation}
	case found:
		text = edge.withUnseenLoad(other)
	}
	if edge.readsLinkedFolder() {
		text.remediation += linkedFileRemediation
	}
	if edge.tooDeep == "" && edge.sureness != sureImport {
		text.remediation = cannotTellRemediation + text.remediation
	}
	if edge.sureness != sureImport || edge.mayBeNoImport() {
		text.remediation += notAnImportRemediation
	}
	return text
}

// asideText is edgeText for an edge that has an aside.
func (e importEdge) asideText() findingText {
	text := edgeTexts[e.fact.Status]
	if e.fact.Status == EdgeMissingTarget {
		text = placeInFileText
	}
	return e.withRootAdvice(text)
}

// withRootAdvice returns text with how to write a path that is a file's only from the root.
func (e importEdge) withRootAdvice(text findingText) findingText {
	if e.isFromRoot() {
		text.remediation += asideFromRootRemediation
	}
	if e.readsLinkedFolder() {
		text.remediation += linkedFileRemediation
	}
	return text
}

// isJoined reports an edge of a file that is there and whose text another path touches.
func (e importEdge) isJoined() bool {
	return e.cause == causeJoined || e.cause == causeFromRootAndJoined
}

func (e importEdge) isFromRoot() bool {
	return e.cause == causeFromRoot || e.cause == causeFromRootAndMarks || e.cause == causeFromRootAndJoined
}

// tooDeepRemediation returns remediation, or what an import of any missing file gets where it would say that the import of an
// ignored one can stay: past the last hop, it loads in no clone.
func (e importEdge) tooDeepRemediation(remediation string) string {
	switch e.cause {
	case causeIgnored, causeUndecided:
		return edgeTexts[EdgeMissingTarget].remediation
	case causeIgnoredAndMarks, causeUndecidedAndMarks:
		return causeTexts[causeMissingAndMarks].remediation
	}
	return remediation
}

// readsLinkedFolder reports an import written from the root in a file that a link leads to, whose folder is then not the
// one the import seems to stand in.
func (e importEdge) readsLinkedFolder() bool {
	return e.isFromRoot() && e.fact.From != e.fromReal
}

// mayBeNoImport reports an edge whose finding also says what to do when it is not meant as an import, though it looks
// like one: Claude Code loads nothing for it.
func (e importEdge) mayBeNoImport() bool {
	return e.tooDeep != "" || e.cause == causeMissingAndNoText || e.fact.Status == EdgeMissingTarget || e.fact.Status == EdgeNotRegular
}

const (
	// cannotTellRemediation opens the remediation of a token that is not clearly a path, since the rule cannot tell
	// whether it is an import or prose (AC-2.5).
	cannotTellRemediation = "Noshow cannot tell whether this is an import or prose that starts with @. "
	// notAnImportRemediation ends the remediation of one that Claude Code loads nothing for, since an agent that is only
	// told how to make it load may add a junk file (consensus panel round 23, Q7).
	notAnImportRemediation = " If this is not meant as an import, such as a package, decorator, path alias, email address or example, put it in a code span whose backticks touch it, as in `@scope/name.js`; Claude Code reads no import there."
)

// These end a presence rule's texts where a file it looks for is there but git ignores it, so that no agent writes over what
// is one person's own.
const (
	ignoredDoesNotCount    = " A file that git ignores does not count, since no other clone has it."
	keepIgnoredRemediation = " Such a file is there already, and git ignores it: do not overwrite it, and ask the person whose file it is before you change it or add it to git."
)

var presenceTexts = map[string]findingText{
	"claude": {
		problem:     "Claude Code is in use in this repository, but it has no project instructions to load.",
		remediation: "Add a CLAUDE.md at the repository's root, or an AGENTS.md, which Claude Code reads when there is no CLAUDE.md.",
	},
	"copilot": {
		problem:     "GitHub Copilot is in use in this repository, but .github/copilot-instructions.md, its repository-wide instructions file, is missing.",
		remediation: "Add .github/copilot-instructions.md, which can point to AGENTS.md for shared instructions.",
	},
	"codex": {
		problem:     "OpenAI Codex is in use in this repository, but the root, where Codex looks first, has no AGENTS.md or AGENTS.override.md. It reads one in a folder below only when it is started in that folder or below it.",
		remediation: "Add an AGENTS.md at the repository's root, with what an agent needs to know wherever it starts.",
	},
}

// These end a broken reference's remediation where they apply: a target that holds a backslash, and a file that a link
// makes a harness load, whose real path the report never names (consensus panel round 11).
const (
	backslashRemediation  = " A backslash in a target is part of a name, not a separator: write / between folders."
	linkedFileRemediation = " This instruction file is reached through a symbolic link, so a relative path in it is read from the folder of the file the link leads to."
)

// linkText and frontmatterValueText are what a broken reference's finding says. The rule cannot tell which fix
// applies, so each says so (AC-2.5).
var (
	linkText = findingText{
		problem:     "This link names a path that does not exist in the repository, so an agent that follows it finds nothing.",
		remediation: "Noshow cannot tell whether the target moved, was never added or is only an example. If it moved, correct the path, which is read from the folder of the file that holds the link; if it was never added, create it; if it is gone, remove the link; if it is an example, put it in a code span.",
	}
	frontmatterValueText = findingText{
		problem:     "This frontmatter value names a path that does not exist in the repository, so an agent that follows it finds nothing.",
		remediation: "Noshow cannot tell whether the target moved, was never added or is only an example. If it moved, correct the path, which is read from the folder of the file that holds the value; if it was never added, create it; if it is gone or only an example, remove the value.",
	}
)
