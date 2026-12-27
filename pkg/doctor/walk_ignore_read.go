package doctor

// readIgnoreFile opens and reads the regular file at real, recording the result so a check that reads the same file
// later reuses it (consensus panel Q16). One that cannot be read, or is larger than max_file_bytes, applies nothing
// and gets a notice that marks the run incomplete, because a rule it holds could include a file the run would leave
// out (consensus panel round 8, Q19 point 3). One that would take the run's total past max_ignore_bytes is not
// compiled (consensus panel round 10, Q21).
func (w *walker) readIgnoreFile(real string) (ignoreFile, bool) {
	var content []byte
	var err error
	if !w.fsCall(func() { content, err = readAtMost(w.fsys, real, w.limits.MaxFileBytes, w.contextLive) }) {
		return ignoreFile{}, false
	}
	w.opened[real] = err
	w.keepAgentText(real, content, err)
	switch {
	case err != nil:
		return ignoreFile{real: real, problem: Notice{Code: NoticeUnreadableFile, Detail: reasonDetail(fileErrorReason(err))}}, true
	case int64(len(content)) > w.limits.MaxFileBytes:
		detail := NoticeDetail{Limit: "max_file_bytes", Value: w.limits.MaxFileBytes}
		return ignoreFile{real: real, problem: Notice{Code: NoticeLimitReached, Detail: detail}}, true
	}
	if int64(len(content)) > w.limits.MaxIgnoreBytes-w.ignoreBytes {
		detail := NoticeDetail{Limit: "max_ignore_bytes", Value: w.limits.MaxIgnoreBytes}
		return ignoreFile{real: real, problem: Notice{Code: NoticeLimitReached, Detail: detail}, overBudget: true}, true
	}
	w.ignoreBytes += int64(len(content))
	return ignoreFile{real: real, rules: parseIgnoreFile(real, content, w.step)}, true
}
