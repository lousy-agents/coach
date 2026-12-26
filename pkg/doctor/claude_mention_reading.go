package doctor

import (
	"path"
	"strings"
)

// mentionFault is why Claude Code loads nothing for an @ mention.
type mentionFault int8

const (
	// mentionMissing: no file has the path from the root.
	mentionMissing mentionFault = iota + 1
	// mentionBeside: no file has it from the root, but one does from the folder of the command or skill.
	mentionBeside
	// mentionBackslash: the path holds a backslash, whatever files there are.
	mentionBackslash
	// mentionAlias: the path starts with @/, and the repository holds the rest of it.
	mentionAlias
)

// brokenMention is an @ mention that Claude Code loads nothing for.
type brokenMention struct {
	fault             mentionFault
	at                Range
	subject, evidence RepositoryText
	// isSoft marks a name that may be a package, a path alias or code.
	isSoft bool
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

func (r *mentionReading) note(fault mentionFault, token importToken, name string) {
	r.broken = append(r.broken, newBrokenMention(fault, token, name))
}

// noteOutside notes a mention that clearly is a path to a file outside the tree. Claude Code cuts punctuation after it.
func (r *mentionReading) noteOutside(token importToken, status EdgeStatus) {
	name := token.name()
	if !token.looksLikePath || path.Base(cleanedImport(name)) == ".." {
		return
	}
	mention := outsideMention{brokenMention: newBrokenMention(mentionAlias, token, name), reason: outsideReasons[status], inCode: token.hidden}
	mention.isSoft = true
	if alias, isAlias := strings.CutPrefix(name, "/"); isAlias && status == EdgeAbsolute {
		mention.alias = alias
		r.aliases = append(r.aliases, alias)
	}
	r.outside = append(r.outside, mention)
}

func newBrokenMention(fault mentionFault, token importToken, name string) brokenMention {
	return brokenMention{
		fault: fault, subject: cutRepositoryText([]byte(name)), evidence: cutRepositoryText(token.written),
		at: Range{StartLine: token.line, EndLine: token.line, StartColumn: token.column, EndColumn: token.column + token.length},
	}
}
