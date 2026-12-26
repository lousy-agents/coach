package doctor

import "slices"

// mentionState gathers what the run finds out about the @ mentions in Claude Code's commands and skills.
type mentionState struct {
	// firstPaths holds, for each real file behind them, the first path that leads to it.
	firstPaths map[string]string
	found      []fileMentions
	at         map[string]int
	notices    []Notice
}

// fileMentions is what the run found at the first path that leads to a real file, with the others.
type fileMentions struct {
	mentionReading
	path   string
	others []string
}

// note keeps what the run read at file. Files come in path order.
func (s *mentionState) note(file walkedFile, reading mentionReading) {
	if s.at == nil {
		s.at = map[string]int{}
	}
	if at, found := s.at[file.real]; found {
		s.found[at].others = append(s.found[at].others, file.path)
		return
	}
	s.at[file.real] = len(s.found)
	s.found = append(s.found, fileMentions{mentionReading: reading, path: file.path})
}

// finishMentions tells path aliases from paths outside the tree, and gives the notices about mentions, once every file is
// read.
func (w *walker) finishMentions() {
	aliases := w.aliasesAmong(w.mentions.aliasNames())
	if w.err != nil {
		return
	}
	for i := range w.mentions.found {
		file := &w.mentions.found[i]
		for _, failure := range file.failures {
			w.noticeImportTarget(failure.Path, failure)
		}
		w.mentions.notices = append(w.mentions.notices, file.settleOutside(aliases)...)
		if file.leftOut {
			w.mentions.notices = append(w.mentions.notices, newNotice(NoticeLimitReached, file.path, NoticeDetail{Limit: "max_edges", Value: int64(w.limits.MaxEdges)}))
		}
	}
}

// settleOutside returns a notice for each mention of a file outside the tree, and counts a path alias that is not in code
// among the broken ones instead.
func (f *fileMentions) settleOutside(aliases map[string]bool) []Notice {
	notices := []Notice{}
	for _, mention := range f.outside {
		if !aliases[mention.alias] {
			notices = append(notices, newNotice(NoticeImportOutsideRoot, f.path, NoticeDetail{
				Reason: mention.reason, Line: mention.at.StartLine, Column: mention.at.StartColumn,
			}))
		} else if !mention.inCode {
			f.broken = append(f.broken, mention.brokenMention)
		}
	}
	slices.SortStableFunc(f.broken, func(a, b brokenMention) int { return compareRanges(&a.at, &b.at) })
	return notices
}

func (s *mentionState) aliasNames() []string {
	names := []string{}
	for _, file := range s.found {
		names = append(names, file.aliases...)
	}
	return names
}
