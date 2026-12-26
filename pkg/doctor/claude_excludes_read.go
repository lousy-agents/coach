package doctor

// maxExcludePatternBytes is how many bytes of claudeMdExcludes the run reads as patterns, far more than any real list
// holds, since matching a path costs time in proportion to them. Each counts as one more than its length, so that a list
// of empty ones ends too.
const maxExcludePatternBytes = 16 << 10

// readExcludes reads the patterns of claudeMdExcludes. One in syntax doctor does not know, or more of them than it
// reads, leaves it unknown what Claude Code loads, so the run is incomplete.
func (w *walker) readExcludes() {
	w.asked = map[string]bool{}
	read := w.excludeTexts()
	texts := read.patterns
	w.settingsSure = read.isSure
	size, unknown := 0, 0
	for _, text := range texts {
		if size += len(text) + 1; size > maxExcludePatternBytes {
			w.excludes = claudeExcludes{}
			w.notice(NoticeCheckFailed, claudeSettingsPath, NoticeDetail{Reason: ReasonTooLong, Count: len(texts)})
			return
		}
		pattern, known := newExcludePattern(text, w.tick)
		if !known {
			unknown++
			continue
		}
		w.excludes.add(pattern, w.folder, w.tick)
	}
	if unknown > 0 && w.err == nil {
		w.notice(NoticeCheckFailed, claudeSettingsPath, NoticeDetail{Reason: ReasonUnsupportedPattern, Count: unknown})
	}
}
