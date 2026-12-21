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
	// imports holds the file's @import tokens when the import checks read it, until they record its edges.
	imports importTokens
}

// textPosition is a 1-based line and byte column, counted after a leading BOM (OQ-13). A line of 0 places nothing.
type textPosition struct {
	line, column int
}

// newAgentText reads an agent file's content, which a read of at most limit+1 bytes returned with err, and, when
// maxTokens is not negative, its first maxTokens @import tokens. It calls tick as it parses, and stops when tick
// returns false.
func newAgentText(content []byte, err error, limit int64, maxTokens int, tick func() bool) agentText {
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
	if maxTokens >= 0 {
		result.imports = findImportTokens(text, maxTokens, tick)
	}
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

// keepAgentText keeps what the matcher read from the .gitignore at real when that is an agent file too, so the
// agent-file check does not open it again (consensus panel Q16).
func (w *walker) keepAgentText(real string, content []byte, err error) {
	if w.spec.isAgentFile(real) {
		w.texts[real] = newAgentText(content, err, w.limits.MaxFileBytes, w.maxImportTokens(), w.tick)
	}
}

// agentText returns what the run read from the real agent file real, reading it the first time a path leads to it,
// and reports false when the run ended.
func (w *walker) agentText(real string) (agentText, bool) {
	if text, found := w.texts[real]; found {
		return text, true
	}
	if err, found := w.opened[real]; found && err != nil {
		w.texts[real] = agentText{err: err}
		return w.texts[real], true
	}
	var content []byte
	var err error
	if !w.fsCall(func() { content, err = readAtMost(w.fsys, real, w.limits.MaxFileBytes, w.contextLive) }) {
		return agentText{}, false
	}
	w.opened[real] = err
	if !w.chargeRead(len(content)) {
		return agentText{}, false
	}
	w.texts[real] = newAgentText(content, err, w.limits.MaxFileBytes, w.agentTokenLimit(), w.tick)
	return w.texts[real], w.err == nil
}

// chargeRead counts the steps reading n bytes of an agent file takes, and reports whether the run may go on.
func (w *walker) chargeRead(n int) bool {
	for range n / readBytesPerCharge {
		if !w.tick() {
			return false
		}
	}
	return w.err == nil
}

// tick counts one step of the checks' work and reports whether they may go on: a limit that stopped the walk does
// not stop the checks of the files it admitted, but an ended context or a broken FS does (DR-13).
func (w *walker) tick() bool {
	w.step()
	return w.err == nil
}
