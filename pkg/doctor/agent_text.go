package doctor

import "strings"

// agentText is what the run keeps from one real agent file, once however many paths lead to it (consensus panel
// Q16): only what the report needs, so a long file costs no more than its notices and its cut applyTo values (review
// round 1, M3).
type agentText struct {
	err      error
	tooLarge bool
	// invalid places the first byte that is not valid UTF-8; its line is 0 when there is none.
	invalid textPosition
	// frontmatter is the file's frontmatter, read whatever the file's name; only a markdown path uses it. problem
	// places frontmatter.problem when it is found.
	frontmatter frontmatter
	problem     textPosition
	// applyToBytes is applyToValuesBytes for frontmatter.applyTo, counted once for the file (review round 2, R2-H1).
	applyToBytes int64
	// blank marks a file that gives Claude Code nothing to load: no text besides frontmatter and comments.
	blank bool
	// imports holds the file's @import tokens when the import checks read it, until they record its edges.
	imports importTokens
	// references holds the file's links and frontmatter references when the broken-reference rule reads it, until the
	// rule takes them, which happens before the text is kept.
	references []reference
}

// textNeeds says what a read of a file keeps beyond its frontmatter: at most maxTokens of its @import tokens, or none
// when maxTokens is negative, and at most maxReferences of its references and one more, or none when maxReferences is
// negative.
type textNeeds struct {
	maxTokens     int
	maxReferences int
}

// textPosition is a 1-based line and byte column, counted after a leading BOM (OQ-13). A line of 0 places nothing.
type textPosition struct {
	line, column int
}

// newAgentText reads an agent file's content, which a read of at most limit+1 bytes returned with err, keeping what
// needs asks for. It calls tick as it parses, and stops when tick returns false.
func newAgentText(content []byte, err error, limit int64, needs textNeeds, tick func() bool) agentText {
	switch {
	case err != nil:
		return agentText{err: err}
	case int64(len(content)) > limit:
		return agentText{tooLarge: true}
	}
	text := withoutBOM(content)
	result := agentText{}
	if offset := firstInvalidUTF8(text, tick); offset >= 0 {
		result.invalid = positionOf(text, offset)
	}
	result.frontmatter, _ = parseFrontmatter(text, tick)
	if problem := result.frontmatter.problem; problem.found() {
		result.problem = positionOf(text, problem.offset)
	}
	result.applyToBytes = applyToValuesBytes(result.frontmatter.applyTo.values, result.frontmatter.applyTo.leftOut, false)
	result.blank = isBlankMemory(text[result.frontmatter.end:], tick)
	if needs.maxTokens >= 0 {
		body := result.frontmatter.end
		if body > 0 {
			body += len(content) - len(text)
		}
		result.imports = findImportTokens(content, body, needs.maxTokens, tick)
	}
	if needs.maxReferences >= 0 {
		result.references = findReferences(text, result.frontmatter, needs.maxReferences, tick)
	}
	result.frontmatter.references = nil
	return result
}

func positionOf(text []byte, offset int) textPosition {
	line, column := position(text, offset)
	return textPosition{line: line, column: column}
}

// isMarkdownPath reports a path whose name ends in .md, in any case, the files whose frontmatter a harness reads.
func isMarkdownPath(path string) bool {
	return len(path) >= 3 && strings.EqualFold(path[len(path)-3:], ".md")
}
