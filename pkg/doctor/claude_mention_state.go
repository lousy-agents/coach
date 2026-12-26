package doctor

import "slices"

// mentionState gathers what the run finds out about the @ mentions in Claude Code's commands and skills.
type mentionState struct {
	// firstPaths holds, for each real file behind them, the first path that leads to it.
	firstPaths map[string]string
	// paths holds every path of a command or skill, and inCycles those files that only a link that leads back up makes one.
	paths    map[string]bool
	inCycles []walkedFile
	found    []fileMentions
	at       map[string]int
	notices  []Notice
	// leftOut counts the notices about files outside the tree, and then the findings, past max_findings_per_rule.
	leftOut int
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
// read. The notices about files outside the tree are bounded as the findings are.
func (w *walker) finishMentions() {
	aliases := w.aliasesAmong(w.mentions.aliasNames())
	left := w.limits.MaxFindingsPerRule
	for i := range w.mentions.found {
		if !w.tick() {
			return
		}
		file := &w.mentions.found[i]
		for _, failure := range file.failures {
			w.noticeImportTarget(failure.Path, failure)
		}
		outside := file.settleOutside(aliases)
		kept := outside[:min(len(outside), left)]
		left -= len(kept)
		w.mentions.leftOut += len(outside) - len(kept)
		for _, mention := range kept {
			w.mentions.notices = append(w.mentions.notices, newNotice(NoticeImportOutsideRoot, file.path, NoticeDetail{
				Reason: mention.reason, Line: mention.at.StartLine, Column: mention.at.StartColumn,
			}))
		}
		if file.leftOut {
			w.mentions.notices = append(w.mentions.notices, newNotice(NoticeLimitReached, file.path, NoticeDetail{Limit: "max_edges", Value: int64(w.limits.MaxEdges)}))
		}
	}
}

// settleOutside returns the mentions of files outside the tree, and counts a path alias that is not in code among the broken
// ones instead.
func (f *fileMentions) settleOutside(aliases map[string]bool) []outsideMention {
	outside := []outsideMention{}
	for _, mention := range f.outside {
		if !aliases[mention.alias] {
			outside = append(outside, mention)
		} else if !mention.inCode {
			f.broken = append(f.broken, mention.brokenMention)
		}
	}
	slices.SortStableFunc(f.broken, func(a, b brokenMention) int { return compareRanges(&a.at, &b.at) })
	return outside
}

func (s *mentionState) aliasNames() []string {
	names := []string{}
	for _, file := range s.found {
		names = append(names, file.aliases...)
	}
	return names
}
