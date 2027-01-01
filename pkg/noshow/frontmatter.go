package noshow

import (
	"bytes"

	"github.com/lousy-agents/coach/pkg/noshow/internal/claudefront"
)

// referenceKeys are the frontmatter keys whose values name files (docs/noshow/spec.md, "References").
var referenceKeys = []string{"see", "references", "requires"}

// frontmatterReaders says whose reading of a file's frontmatter the run needs, which the paths that lead to the file decide.
type frontmatterReaders struct {
	// copilot is set when Copilot reads the file as one of its instruction files, rule when Claude Code reads it as a
	// rule, and other when an agent reads it at a path that is no such instruction file.
	copilot, rule, other bool
}

// frontmatter is what the run keeps from a file's frontmatter, read once by each reader the file has: only what the report
// copies, so a long value costs no more than its cut copy (review round 1, M3).
type frontmatter struct {
	// body is where Claude Code starts reading the rest of the file, and links where the reader of the file's links does.
	body, links int
	// ruleKeys is what Claude Code reads from the file as a rule, or from any other file for its references, and applyTo
	// what VS Code reads.
	ruleKeys, applyTo keyReading
	// references holds the values of see, references and requires, until the file's references are checked.
	references []frontmatterString
}

// keyReading is what one reader finds for the key that says which files a file is for.
type keyReading struct {
	patterns patternList
	// problem says why the reader does not use the key, or why another may not read it the same way.
	problem keyProblem
	// unmatchable holds the patterns that match none of the files they are meant for.
	unmatchable patternProblems
	// givesPaths says that the reader of a rule read paths that are not empty.
	givesPaths bool
	// undecided says why the run cannot tell what the reader reads. at places the first key whose value that leaves open,
	// and referencesAt the first of those that is a reference key.
	undecided        NoticeReason
	at, referencesAt textPosition
}

// frontmatterString is one string a key gives, and where it starts and ends in the text, quotes included.
type frontmatterString struct {
	text        []byte
	offset, end int
}

// readFrontmatter reads the frontmatter of text, which holds no BOM, for each of readers. It gathers what the reference keys
// give when withReferences is set.
func readFrontmatter(text []byte, readers frontmatterReaders, withReferences bool, tick func() bool) frontmatter {
	front := frontmatter{}
	block, found := claudefront.Find(text)
	if found {
		front.body, front.links = block.Body, block.Body
	}
	if found && readers.other {
		read := readClaudeFrontmatter(text, block, readers.rule, withReferences, tick)
		front.ruleKeys, front.references = read.keys, read.references
	}
	if readers.rule && !front.ruleKeys.givesPaths {
		front.ruleKeys.noteLost(lostPaths(text, block, found, tick))
	}
	if readers.copilot {
		read := readCopilotFrontmatter(text, tick)
		front.applyTo = read.applyTo
		if !readers.other {
			front.links = read.body
		}
		if !readers.other && withReferences {
			front.references = read.references
		}
	}
	return front
}

// mayGiveKey reports whether block may give one of names: it holds the name, or a backslash, which may write one of its
// letters.
func mayGiveKey(block []byte, names []string) bool {
	for _, name := range names {
		if bytes.Contains(block, []byte(name)) {
			return true
		}
	}
	return bytes.IndexByte(block, '\\') >= 0
}
