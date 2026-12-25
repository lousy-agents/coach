package doctor

// findingText is what a finding says is wrong and what to do about it, in fixed words: repository text goes only in
// subject and evidence, where it is marked as data (DR-15).
type findingText struct {
	problem, remediation string
}

var edgeTexts = map[EdgeStatus]findingText{
	EdgeMissingTarget: {
		problem:     "This @import names a file that does not exist in the repository, so Claude Code loads nothing for it.",
		remediation: "Create the file, or change the import to name an existing file; a relative path is read from the folder of the file that holds the import.",
	},
	EdgeNotRegular: {
		problem:     "This @import names a directory or a special file, which Claude Code does not load as instructions.",
		remediation: "Import a file instead, such as one inside the directory.",
	},
	EdgeTooLarge: {
		problem:     "This @import names a file larger than max_file_bytes, which doctor does not read, so nothing checks what Claude Code loads from it.",
		remediation: "Split the file into smaller files and import those, or raise Limits.MaxFileBytes for the run.",
	},
	EdgeUnreadable: {
		problem:     "This @import names a path doctor could not look at or read, so nothing checks what Claude Code loads from it.",
		remediation: "Make the file readable, or check the run's notices for why it could not be read.",
	},
	EdgeTooDeep: {
		problem:     "Claude Code expands imports only four hops deep, so it does not load this file.",
		remediation: "Import it from a file fewer hops from CLAUDE.md, or inline it.",
	},
	EdgeHome: {
		problem:     "This @import names a file in the home folder, outside the repository: Claude Code loads it only after a one-time approval in an interactive session, and another clone may not have it.",
		remediation: "Move the file into the repository and import it by a relative path, or keep the import if every user is meant to supply their own copy.",
	},
	EdgeAbsolute: {
		problem:     "This @import names an absolute path, outside the repository: Claude Code loads it only after a one-time approval in an interactive session, and another clone or machine may not have it.",
		remediation: "Move the file into the repository and import it by a relative path.",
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

// proseRemediation opens the remediation of a token that is not clearly a path, since the rule cannot tell whether
// it is an import or prose (AC-2.5).
const proseRemediation = "Doctor cannot tell whether this is an import or prose that starts with @. If it is prose, write it so the @ does not start the line or follow a space, or put it in a code span. If it is an import: "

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
		problem:     "OpenAI Codex is in use in this repository, but there is no AGENTS.md or AGENTS.override.md at the root for it to load.",
		remediation: "Add an AGENTS.md at the repository's root.",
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
		remediation: "Doctor cannot tell whether the target moved, was never added or is only an example. If it moved, correct the path, which is read from the folder of the file that holds the link; if it was never added, create it; if it is gone, remove the link; if it is an example, put it in a code span.",
	}
	frontmatterValueText = findingText{
		problem:     "This frontmatter value names a path that does not exist in the repository, so an agent that follows it finds nothing.",
		remediation: "Doctor cannot tell whether the target moved, was never added or is only an example. If it moved, correct the path, which is read from the folder of the file that holds the value; if it was never added, create it; if it is gone or only an example, remove the value.",
	}
)
