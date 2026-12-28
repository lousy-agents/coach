package noshow

import "slices"

// settleMentions tells path aliases from paths outside the tree, and gives the notices about mentions, for the files noted
// since the last time. It keeps the first max_findings_per_rule findings, and as many notices about files outside the tree,
// and counts the rest.
func (w *walker) settleMentions() {
	s := &w.mentions
	aliases := w.aliasesAmong(s.aliasNames())
	for ; s.settled < len(s.found); s.settled++ {
		if !w.tick() {
			return
		}
		file := &s.found[s.settled]
		file.outside = w.withoutOpenAliases(file.path, file.outside, aliases)
		for _, failure := range file.failures {
			w.noticeImportTarget(failure.Path, failure)
		}
		s.noticeOutside(file.path, file.settleOutside(aliases), w.limits.MaxFindingsPerRule)
		if file.leftOut {
			s.notices = append(s.notices, newNotice(NoticeLimitReached, file.path, NoticeDetail{Limit: "max_edges", Value: int64(w.limits.MaxEdges)}))
		}
		kept := min(len(file.broken), w.limits.MaxFindingsPerRule-s.reported)
		s.reported += kept
		s.leftOut += len(file.broken) - kept
		file.mentionReading = mentionReading{broken: slices.Clone(file.broken[:kept])}
	}
	s.pending = 0
}

// noticeOutside gives a notice of each of outside, mentions in the file at path, up to limit in the run.
func (s *mentionState) noticeOutside(path string, outside []outsideMention, limit int) {
	kept := min(len(outside), limit-s.outsideNoticed)
	s.outsideNoticed += kept
	s.leftOut += len(outside) - kept
	for _, mention := range outside[:kept] {
		s.notices = append(s.notices, newNotice(NoticeImportOutsideRoot, path, NoticeDetail{
			Reason: mention.reason, Line: mention.at.StartLine, Column: mention.at.StartColumn,
		}))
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
	for _, file := range s.found[s.settled:] {
		names = append(names, file.aliases...)
	}
	return names
}
