package noshow

// mentionFault is why Claude Code loads nothing for an @ mention.
type mentionFault int8

const (
	// mentionMissing: no file has the path, which clearly is one, and mentionMaybe: which may be a package or code instead.
	// mentionMissingBackslash is mentionMissing for a path with a backslash.
	mentionMissing mentionFault = iota + 1
	mentionMaybe
	mentionMissingBackslash
	// mentionBeside: no file has it from the root, but one does from the folder of the command or skill.
	mentionBeside
	// mentionBesideUndecided is mentionBeside where the run cannot tell whether that file is a command or skill itself.
	mentionBesideUndecided
	// mentionBackslash: the path holds a backslash, and a file has it with a / there.
	mentionBackslash
	// mentionEscapedSpace: a backslash stands before a space in the path of a file.
	mentionEscapedSpace
	// mentionSpaced: the path of a file goes on after a space.
	mentionSpaced
	// mentionGlued: the @ stands right after another character, and the path is a file's.
	mentionGlued
	// mentionTrailing: text goes on right after the path of a file.
	mentionTrailing
	// mentionAlias: the path starts with @/, and the repository holds the rest of it.
	mentionAlias
)

// brokenMention is an @ mention that Claude Code loads nothing for.
type brokenMention struct {
	fault             mentionFault
	at                Range
	subject, evidence RepositoryText
}

// outsideMention is an @ mention of a file outside the tree. alias is the path after its @/, when it starts with that.
type outsideMention struct {
	brokenMention
	reason NoticeReason
	alias  string
	// inCode marks one in code or a comment.
	inCode bool
}

// mentionReading is what the run found out about the @ mentions in one real file.
type mentionReading struct {
	broken  []brokenMention
	outside []outsideMention
	// aliases holds the alias of each of outside that has one.
	aliases  []string
	failures []Notice
	// leftOut marks a file with more mentions than max_edges, of which the run read the first.
	leftOut bool
}
