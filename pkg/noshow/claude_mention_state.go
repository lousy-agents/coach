package noshow

// mentionState gathers what the run finds out about the @ mentions in Claude Code's commands and skills.
type mentionState struct {
	// firstPaths holds, for each real file behind them, the first path that leads to it.
	firstPaths map[string]string
	// maybe holds such a path for each file that only a link elsewhere may make one, which a scoped run cannot tell.
	maybe map[string]string
	// paths holds every path of a command or skill, and inCycles those files that only a link that leads back up makes one.
	paths    map[string]bool
	inCycles []walkedFile
	found    []fileMentions
	at       map[string]int
	notices  []Notice
	// settled counts those of found that are settled, pending the mentions in the others, and reported and outsideNoticed
	// the findings and the notices about files outside the tree so far.
	settled, pending, reported, outsideNoticed int
	// leftOut counts the notices about files outside the tree, and the findings, past max_findings_per_rule.
	leftOut int
}

// maxPendingMentions bounds the mentions that wait to be settled, so that what a run keeps does not grow with the number of
// commands. Settling goes through the tree's files, so each file does not get its own.
const maxPendingMentions = 1 << 13

// fileMentions is what the run found at the first path that leads to a real file, with the others.
type fileMentions struct {
	mentionReading
	path   string
	others []string
}

// noteMentions keeps what the run read at file. Files come in path order.
func (w *walker) noteMentions(file walkedFile, reading mentionReading) {
	s := &w.mentions
	if s.at == nil {
		s.at = map[string]int{}
	}
	if at, found := s.at[file.real]; found {
		s.found[at].others = append(s.found[at].others, file.path)
		return
	}
	s.at[file.real] = len(s.found)
	s.found = append(s.found, fileMentions{mentionReading: reading, path: file.path})
	w.forgetMentions(file.real)
	if s.pending += len(reading.broken) + len(reading.outside); s.pending >= maxPendingMentions {
		w.settleMentions()
	}
}

// forgetMentions drops the mentions from what the run keeps of the text at real, once they are noted.
func (w *walker) forgetMentions(real string) {
	text := w.texts[real]
	text.mentions = mentionReading{}
	w.texts[real] = text
}
