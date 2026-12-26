package doctor

// keepAgentText keeps what the matcher read from the .gitignore at real when that is an agent file too, so the
// agent-file check does not open it again (consensus panel Q16).
func (w *walker) keepAgentText(real string, content []byte, err error) {
	if w.spec.isAgentFile(real) {
		w.texts[real] = newAgentText(content, err, w.limits.MaxFileBytes, textNeeds{readers: everyReader, maxTokens: w.maxImportTokens(), maxReferences: -1}, w.tick)
	}
}

// agentText returns what the run read from the real agent file real, reading it the first time a path leads to it,
// and reports false when the run ended.
func (w *walker) agentText(real string) (agentText, bool) {
	if text, found := w.texts[real]; found && !w.references.awaits(real) {
		return text, true
	}
	if err, found := w.opened[real]; found && err != nil {
		w.references.noteRead(real, nil, w.limits.MaxReferences)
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
	needs := textNeeds{readers: w.frontmatterReaders[real], maxTokens: w.agentTokenLimit(), maxReferences: -1}
	if w.references.awaits(real) {
		needs.maxReferences = w.limits.MaxReferences
	}
	text := newAgentText(content, err, w.limits.MaxFileBytes, needs, w.tick)
	w.references.noteRead(real, text.references, w.limits.MaxReferences)
	text.references = nil
	if path := w.mentions.firstPaths[real]; path != "" && text.err == nil && !text.tooLarge && w.err == nil {
		body := withoutBOM(content)
		text.mentions = w.readMentions(path, findMentions(body, text.frontmatter.body, w.maxImportTokens()-1, w.tick))
	}
	w.texts[real] = text
	return text, w.err == nil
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

// everyReader is for a file read before the run knows which paths lead to it.
var everyReader = frontmatterReaders{copilot: true, rule: true, other: true}

// noteFrontmatterReaders notes, for the real file behind each of files, the readers its paths give it.
func (w *walker) noteFrontmatterReaders(files []walkedFile) {
	w.frontmatterReaders = map[string]frontmatterReaders{}
	for _, file := range files {
		if !isMarkdownPath(file.path) {
			continue
		}
		readers := w.frontmatterReaders[file.real]
		isCopilot := w.spec.instructionFormatOf(file.path) == copilotScopedFormat
		readers.copilot = readers.copilot || isCopilot
		readers.other = readers.other || !isCopilot
		readers.rule = readers.rule || isClaudeRule(file.path)
		w.frontmatterReaders[file.real] = readers
	}
}
