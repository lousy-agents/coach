package doctor

import "strings"

// mentionsInCycles looks for commands and skills below the links that the walk did not follow, because each leads to a
// folder that it lies in. Claude Code follows them (Claude Code 2.1.358).
type mentionsInCycles struct {
	*walker
	folders mentionFolders
	// done holds the real folders gone through, which hold the same files however many links lead there.
	done map[mentionFolder]bool
	// asked holds the folders that the links gone through lead to, by what Claude Code looks for right there.
	asked map[mentionFolder]bool
}

// noteMentionFilesInCycles notes the commands and skills below such links. Each has another path, where the walk saw it, and
// is noted once.
func (w *walker) noteMentionFilesInCycles(folders mentionFolders) {
	look := mentionsInCycles{walker: w, folders: folders, done: map[mentionFolder]bool{}, asked: map[mentionFolder]bool{}}
	for _, link := range w.agentCycles() {
		if !look.noteBelow(link) {
			return
		}
	}
}

// noteBelow returns false when the run must stop.
func (m mentionsInCycles) noteBelow(link agentCycle) bool {
	for _, place := range m.folders.at(link.path) {
		asked := mentionFolder{path: link.target + strings.TrimPrefix(place.path, link.path), kind: place.kind}
		if m.asked[asked] {
			continue
		}
		m.asked[asked] = true
		if !m.noteIn(place) {
			return false
		}
	}
	return true
}

func (m mentionsInCycles) noteIn(place mentionFolder) bool {
	target, ok := m.resolveImportTarget(".", place.path)
	at := mentionFolder{path: target.real, kind: place.kind}
	if !ok || !target.mode.IsDir() || m.done[at] {
		return ok
	}
	m.done[at] = true
	files := m.filesThrough(place.path, target.real)
	for _, file := range m.folders.among(files) {
		if _, noted := m.mentions.firstPaths[file.real]; !noted && m.scope.coversReal(file.real) {
			m.mentions.firstPaths[file.real] = file.path
			m.mentions.inCycles = append(m.mentions.inCycles, file)
		}
	}
	return m.err == nil
}
