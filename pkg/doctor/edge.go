package doctor

// Edge is one Claude @import the run found, in the file Claude Code loads at From.
type Edge struct {
	// From is the repo-relative path of the file that holds the import.
	From string `json:"from"`
	// Range places the import's token, from its @ to the end of its path.
	Range Range `json:"range"`
	// Type is "hard-import", Claude Code's @path syntax.
	Type string `json:"type"`
	// Target is the import's path as written, with each escaped space read as a space.
	Target RepositoryText `json:"target"`
	// To is the repo-relative path, with no symbolic link in it, of what the import names inside the tree, when that
	// exists; it is empty otherwise. A too-deep import has one when it names a regular file, whether or not another
	// route reaches that file. To can name a file the walk did not admit, such as a git-ignored file, which a custom
	// rule's Reader refuses: judge an import by its Status, not by whether Reader can read To.
	To string `json:"to,omitempty"`
	// Hop is how many imports Claude Code follows to reach this one: 1 for an import in a file it loads itself.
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
	// EdgeMissingTarget is an import of a path inside the tree where nothing is, or of a link that leads nowhere.
	EdgeMissingTarget EdgeStatus = "missing-target"
	// EdgeNotRegular is an import of a directory or a special file, which Claude Code does not load.
	EdgeNotRegular EdgeStatus = "not-regular"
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
	// EdgeTooDeep is an import past the hop limit, which Claude Code does not expand. The run never reads its target.
	// When the path is clearly one, the run looks it up to tell whether another route reaches the file within the hop
	// limit, and sets To when it names a regular file.
	EdgeTooDeep EdgeStatus = "too-deep"
)
