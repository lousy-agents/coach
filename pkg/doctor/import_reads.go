package doctor

// loadedFiles returns the first hop's files, the real files behind the agent paths Claude Code loads itself, in path
// order, and notes every path it loads each one at.
func (w *walker) loadedFiles(files []walkedFile) []importReach {
	level := []importReach{}
	loads := newClaudeLoads(files, w.harnessesInUse()["claude"])
	for _, file := range files {
		if !w.spec.isAgentFile(file.path) || !loads.loads(file.path, w.spec.harnessOf(file.path)) {
			continue
		}
		w.imports.loadedPaths[file.path] = true
		if !w.imports.reached[file.real] {
			w.imports.reached[file.real] = true
			level = append(level, importReach{path: file.path, real: file.real})
		}
		w.imports.loadedAt[file.real] = append(w.imports.loadedAt[file.real], file.path)
	}
	return level
}

// cutImports stops the import checks at max_edges, with one limit-reached notice at the file whose import would pass
// it. Files already queued are still read, so every recorded edge's target is classified.
func (w *walker) cutImports(path string) {
	w.imports.cut = true
	w.imports.notices = append(w.imports.notices,
		newNotice(NoticeLimitReached, path, NoticeDetail{Limit: "max_edges", Value: int64(w.limits.MaxEdges)}))
}

// importText returns what the run read from the real file real, reading it, with its imports, the first time.
func (w *walker) importText(real string) (agentText, bool) {
	w.withImports = true
	defer func() { w.withImports = false }()
	return w.agentText(real)
}

// dropImportTokens frees a file's tokens once its edges are recorded.
func (w *walker) dropImportTokens(real string) {
	if text, found := w.texts[real]; found {
		text.imports = importTokens{}
		w.texts[real] = text
	}
}

// maxImportTokens is how many tokens a file the import checks read keeps: one more than max_edges, so a file that
// holds more is known to. A .gitignore the matcher reads is read during the walk, before the checks know whether
// Claude Code loads it, so its tokens are kept too; few files are both.
func (w *walker) maxImportTokens() int { return w.limits.MaxEdges + 1 }

// agentTokenLimit is maxImportTokens for a read the import checks make, and -1, which keeps no tokens, for any other.
func (w *walker) agentTokenLimit() int {
	if w.withImports {
		return w.maxImportTokens()
	}
	return -1
}

// readBytesPerCharge is how many bytes of an agent file count as one step of the run's work.
const readBytesPerCharge = 256

// noteAgentReals notes the real file behind every agent path, whose own check reports a failure to read it.
func (w *walker) noteAgentReals(files []walkedFile) {
	for _, file := range files {
		if w.spec.isAgentFile(file.path) {
			w.agentReals[file.real] = true
		}
	}
}
