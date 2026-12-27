package doctor

import (
	"math"
	"slices"
)

// reachLoadedFiles queues the real files behind the paths Claude Code loads by itself, in path order, and notes every path
// it loads each one at. candidates are the files an agent may load, in path order.
func (w *walker) reachLoadedFiles(candidates []walkedFile) claudeLoads {
	loads := w.newClaudeLoads(candidates)
	for _, file := range candidates {
		if loads.loads(file.path) && w.err == nil {
			w.loadByItself(file)
		}
	}
	for _, file := range loads.throughCycles {
		if len(w.imports.loadedAt[file.real]) == 0 && w.err == nil {
			w.loadByItself(file)
		}
	}
	w.loadRulesInCycles(loads.rulesInCycles)
	return loads
}

// loadByItself queues file, which Claude Code loads by itself, unless claudeMdExcludes names it.
func (w *walker) loadByItself(file walkedFile) {
	w.imports.loadedPaths[file.path] = true
	if w.isExcludedMemory(file) {
		w.imports.excludedPaths[file.path] = true
		w.noticeExcluded(file.path)
		return
	}
	w.imports.roots = append(w.imports.roots, file)
	w.imports.reach(file.path, file.real, 0)
	at := w.imports.loadedAt[file.real]
	place, _ := slices.BinarySearch(at, file.path)
	w.imports.loadedAt[file.real] = slices.Insert(at, place, file.path)
}

// cutImports stops the import checks at max_edges, with one limit-reached notice at the file whose import would pass
// it. Files already queued are still read, so every recorded edge's target is classified.
func (w *walker) cutImports(path string) {
	w.imports.cut = true
	w.noticeEdgeLimit(path)
}

func (w *walker) noticeEdgeLimit(path string) {
	given := newNotice(NoticeLimitReached, path, NoticeDetail{Limit: "max_edges", Value: int64(w.limits.MaxEdges)})
	if !slices.ContainsFunc(w.imports.notices, given.equal) {
		w.imports.notices = append(w.imports.notices, given)
	}
}

// importText returns what the run read from the real file real, reading it, with its imports, the first time.
func (w *walker) importText(real string) (agentText, bool) {
	w.withImports = true
	defer func() { w.withImports = false }()
	return w.agentText(real)
}

// dropImportTokens frees a file's tokens once its edges are recorded, unless a second reading may go through them again. That
// needs no glued ones, since none of them blocks.
func (w *walker) dropImportTokens(real string) {
	if w.rereading || len(w.excludes.patterns) > 0 {
		w.forgetGluedTokens(real)
		return
	}
	w.forgetImportTokens(real)
}

func (w *walker) forgetGluedTokens(real string) {
	text, found := w.texts[real]
	if !found || !slices.ContainsFunc(text.imports.tokens, func(token importToken) bool { return token.isGlued }) {
		return
	}
	text.imports.tokens = slices.Clone(slices.DeleteFunc(text.imports.tokens, func(token importToken) bool { return token.isGlued }))
	w.texts[real] = text
}

func (w *walker) forgetImportTokens(real string) {
	if text, found := w.texts[real]; found {
		text.imports = importTokens{}
		w.texts[real] = text
	}
}

// maxImportTokens is how many tokens a file the import checks read keeps: one more than max_edges, so a file that
// holds more is known to, and at most one fewer than fit in an int. A .gitignore the matcher reads is read during the
// walk, before the checks know whether Claude Code loads it, so its tokens are kept too; few files are both.
func (w *walker) maxImportTokens() int { return min(w.limits.MaxEdges, math.MaxInt-2) + 1 }

// agentTokenLimit is maxImportTokens for a read the import checks make, and -1, which keeps no tokens, for any other.
func (w *walker) agentTokenLimit() int {
	if w.withImports {
		return w.maxImportTokens()
	}
	return -1
}

// readBytesPerCharge is how many bytes of an agent file count as one step of the run's work.
const readBytesPerCharge = 256
