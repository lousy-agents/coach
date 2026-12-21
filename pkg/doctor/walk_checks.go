package doctor

import (
	"slices"
	"strings"
)

// checkAgentFiles runs the import checks, then reads each agent file the walk admitted, in path order, and applies
// the text and frontmatter rules (DR-10, docs/doctor/spec.md, "Text", "Frontmatter" and "Imports"). The import checks
// read the files Claude Code loads and the files they import; an agent file no check reads gets a check-failed
// notice: an empty list of findings must never read as all clear (DR-8). One that cannot be read gets an
// unreadable-file notice instead, and one larger than max_file_bytes a limit-reached notice. Each real file is read
// once, however many paths links give it, and the result is reused at every path, a .gitignore the matcher read
// included (consensus panel Q16). A path whose .gitignore already got its unreadable-file or max_file_bytes notice gets
// no second one. Each agent path counts as a step, a path whose file was read already included, so a deadline lands
// inside a fan of links too (review round 2, R2-H1).
func (w *walker) checkAgentFiles() {
	files := w.sortedFiles()
	w.noteAgentReals(files)
	w.checkImports(files)
	if w.err != nil {
		return
	}
	for _, file := range files {
		if !w.spec.isAgentFile(file.path) {
			continue
		}
		if !w.tick() {
			return
		}
		text, ok := w.agentText(file.real)
		if !ok {
			return
		}
		w.checkAgentText(file.path, text)
	}
}

// sortedFiles returns the admitted files in UTF-8 byte order of their paths, which is not the order a depth-first
// walk meets them: "a-c" sorts before "a/b" (DR-3, AC-2.6).
func (w *walker) sortedFiles() []walkedFile {
	files := slices.Clone(w.files)
	slices.SortFunc(files, func(a, b walkedFile) int { return strings.Compare(a.path, b.path) })
	return files
}

// facts lists the agent files the walk admitted and counts every admitted file; it lists them all only when the
// caller asked.
func (w *walker) facts(listFiles bool) Facts {
	facts := Facts{AgentFiles: []string{}, FileCount: len(w.files), ApplyTo: w.applyTo, Edges: w.importFacts()}
	if facts.ApplyTo == nil {
		facts.ApplyTo = []ApplyToFact{}
	}
	if listFiles {
		facts.Files = make([]string, 0, len(w.files))
	}
	for _, file := range w.sortedFiles() {
		if w.spec.isAgentFile(file.path) {
			facts.AgentFiles = append(facts.AgentFiles, file.path)
		}
		if listFiles {
			facts.Files = append(facts.Files, file.path)
		}
	}
	return facts
}
