package doctor

// excludeTexts returns the patterns in the settings file, or none when it is not there or Claude Code cannot read it.
func (w *walker) excludeTexts() settingsExcludes {
	if _, listed := w.knownFact(".claude"); !listed {
		return settingsExcludes{}
	}
	target, ok := w.resolveImportTarget(".", claudeSettingsPath)
	if !ok {
		return settingsExcludes{}
	}
	ignored := !w.isAdmitted(claudeSettingsPath)
	if ignored {
		w.noticeIgnoredSettings(target)
	}
	if target.status != EdgeOK {
		return settingsExcludes{}
	}
	return w.settingsExcludes(target.real, ignored)
}

// noticeIgnoredSettings reports a settings file that the walk left out and that Claude Code reads all the same, or what
// keeps the run from reading it.
func (w *walker) noticeIgnoredSettings(target importTarget) {
	switch target.status {
	case EdgeSymlinkOutside:
		if !w.hasNotice(NoticeSymlinkOutsideRoot, ".claude") && !w.hasNotice(NoticeSymlinkOutsideRoot, claudeSettingsPath) {
			w.outsideLink(claudeSettingsPath, target.outside)
		}
	case EdgeUnreadable:
		if !w.walkNoticed(target.failure) {
			w.notices = append(w.notices, target.failure)
		}
	case EdgeOK:
		w.noticeReadThoughIgnored(claudeSettingsPath)
	}
}

// settingsExcludes reads the settings file at real, and keeps what it read for the file's own check and for an import of
// it. That check reports one it cannot read, unless the walk left the file out.
func (w *walker) settingsExcludes(real string, ignored bool) settingsExcludes {
	var content []byte
	var err error
	if !w.fsCall(func() { content, err = readAtMost(w.fsys, real, w.limits.MaxFileBytes, w.contextLive) }) {
		return settingsExcludes{}
	}
	w.opened[real] = err
	if !w.chargeRead(len(content)) {
		return settingsExcludes{}
	}
	text := newAgentText(content, err, w.limits.MaxFileBytes, textNeeds{maxTokens: w.maxImportTokens(), maxReferences: -1}, w.tick)
	w.texts[real] = text
	if text.err != nil || text.tooLarge {
		if ignored || !w.scope.covers(claudeSettingsPath) {
			w.checkAgentText(walkedFile{path: claudeSettingsPath, real: real}, text)
		}
		return settingsExcludes{}
	}
	w.hooks.noteSettings(content)
	return claudeMdExcludesIn(withoutBOM(content), w.tick)
}
