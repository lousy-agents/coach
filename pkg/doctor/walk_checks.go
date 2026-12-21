package doctor

import (
	"io/fs"
	"slices"
	"strings"
)

// checkAgentFiles opens each agent file the walk admitted, in path order. No check in this version reads one, so an
// agent file that opens gets a check-failed notice: an empty list of findings must never read as all clear (DR-8).
// One that cannot be opened gets an unreadable-file notice instead. Each real file is opened once, however many paths
// links give it, and the result is reused at every path, a .gitignore the matcher read included (consensus panel
// Q16); the checks that read files keep that rule. A path whose .gitignore already got its unreadable-file notice
// gets no second one.
func (w *walker) checkAgentFiles() {
	for _, file := range w.sortedFiles() {
		if !w.spec.isAgentFile(file.path) {
			continue
		}
		err, found := w.opened[file.real]
		if !found && !w.fsCall(func() { err = openAndClose(w.fsys, file.real) }) {
			return
		}
		w.opened[file.real] = err
		switch {
		case err != nil && w.fileNoticed[file.path]:
		case err != nil:
			w.notice(NoticeUnreadableFile, file.path, reasonDetail(fileErrorReason(err)))
		default:
			w.notice(NoticeCheckFailed, file.path, reasonDetail(ReasonChecksNotImplemented))
		}
	}
}

func openAndClose(fsys fs.FS, name string) error {
	file, err := fsys.Open(name)
	if err != nil {
		return err
	}
	return file.Close()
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
	facts := Facts{AgentFiles: []string{}, FileCount: len(w.files)}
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
