package noshow

// Edge is one Claude @import the run found, in the file Claude Code loads at From.
type Edge struct {
	// From is the repo-relative path of the file that holds the import.
	From string `json:"from"`
	// Range places the import's token, from its @ to the end of its path, a #section and punctuation right after it
	// included.
	Range Range `json:"range"`
	// Type is "hard-import", Claude Code's @path syntax.
	Type string `json:"type"`
	// Target is the import's path as Claude Code reads it: with each escaped space read as a space, and without a #section
	// or, after a .md file's name, the punctuation that follows it. A path written with backslashes is whole here, though
	// Claude Code stops at the first.
	Target RepositoryText `json:"target"`
	// To is the repo-relative path, with no symbolic link in it, of what the import names inside the tree, when that
	// exists; it is empty otherwise. A too-deep import has one when it names a regular file, whether or not another
	// route reaches that file. To can name a file the walk did not admit, such as a git-ignored file, which a custom
	// rule's Reader refuses: judge an import by its Status, not by whether Reader can read To.
	To string `json:"to,omitempty"`
	// Hop is how many imports Claude Code follows to reach this one, in the order it reads them: 1 for an import in a file
	// it loads itself.
	Hop int `json:"hop"`
	// Status says what the import's target is.
	Status EdgeStatus `json:"status"`
}

// EdgeStatus says where an import leads.
type EdgeStatus string

const (
	// EdgeOK is an import of a regular file inside the tree that the run read. The file may be one the walk did not
	// admit, such as a git-ignored one, which a custom rule's FileReader does not read.
	EdgeOK EdgeStatus = "ok"
	// EdgeMissingTarget is an import of a path inside the tree where nothing is, or of a link that leads nowhere. So is one
	// with text or a line number right after its path, which Claude Code reads as part of the name, though a file has the path
	// without it: Target then holds the text too, and To is empty.
	EdgeMissingTarget EdgeStatus = "missing-target"
	// EdgeNotRegular is an import of a directory or a special file, which Claude Code does not load.
	EdgeNotRegular EdgeStatus = "not-regular"
	// EdgeNotText is an import of a name whose extension Claude Code does not load, such as an image's. The run never reads
	// such a file, and To is empty when there is none.
	EdgeNotText EdgeStatus = "not-text"
	// EdgeExcluded is an import of a file that claudeMdExcludes, in the repository's own .claude/settings.json, keeps
	// Claude Code from loading. The run does not follow it either.
	EdgeExcluded EdgeStatus = "excluded"
	// EdgeTooLarge is an import of a file larger than max_file_bytes, which the run did not read.
	EdgeTooLarge EdgeStatus = "too-large"
	// EdgeUnreadable is an import of a path the run could not look at or read.
	EdgeUnreadable EdgeStatus = "unreadable"
	// EdgeHome is an import of a ~/ path, in the home folder.
	EdgeHome EdgeStatus = "home"
	// EdgeAbsolute is an import of an absolute path, a Windows drive path such as C:/notes.md among them.
	EdgeAbsolute EdgeStatus = "absolute"
	// EdgePathTraversal is an import whose .. segments rise above the root.
	EdgePathTraversal EdgeStatus = "path-traversal"
	// EdgeSymlinkOutside is an import that leads outside the tree through a symbolic link.
	EdgeSymlinkOutside EdgeStatus = "symlink-outside"
	// EdgeGlued is no import to Claude Code, since the @ stands right after another character, such as a quote or a bracket.
	// The run lists it because To, the file it names, is there and nothing else loads that file.
	EdgeGlued EdgeStatus = "glued"
	// EdgeInHTML is no import to Claude Code, since the @ stands in an HTML block, which starts at a line with a tag and ends at
	// a blank line. The run lists it because To, the file it names, is there and nothing else loads that file.
	EdgeInHTML EdgeStatus = "in-html"
	// EdgeTooDeep is an import past the hop limit, which Claude Code does not expand. To is set when it names a file that
	// Claude Code would load from nearer.
	EdgeTooDeep EdgeStatus = "too-deep"
	// EdgeAlreadyRead is an import of a file that Claude Code never loads, because it took the file for read when it went
	// through an AGENTS.md of a folder above, which it then left out for that folder's CLAUDE.md.
	EdgeAlreadyRead EdgeStatus = "already-read"
)
