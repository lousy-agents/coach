package doctor

import "slices"

// checkAgentText reports what the run read at the agent file path.
func (w *walker) checkAgentText(path string, text agentText) {
	switch {
	case (text.err != nil || text.tooLarge) && w.fileNoticed[path]:
	case text.err != nil:
		w.notice(NoticeUnreadableFile, path, reasonDetail(fileErrorReason(text.err)))
	case text.tooLarge:
		w.notice(NoticeLimitReached, path, NoticeDetail{Limit: "max_file_bytes", Value: w.limits.MaxFileBytes})
	default:
		w.checkReadText(path, text)
	}
}

// checkReadText reports what the text rules found in a file the run read: invalid UTF-8, then frontmatter that does
// not parse or the applyTo bound, then, for a file the import checks do not read, the check-failed notice, because no
// check decides yet whether Claude Code expands imports in it (#1427).
func (w *walker) checkReadText(path string, text agentText) {
	if text.invalid.line > 0 {
		w.notice(NoticeInvalidUTF8, path, NoticeDetail{Line: text.invalid.line, Column: text.invalid.column})
	}
	if isMarkdownPath(path) {
		w.recordFrontmatter(path, text)
	}
	if !w.imports.loadedPaths[path] && !w.ignoredLoads.paths[path] {
		w.notice(NoticeCheckFailed, path, reasonDetail(ReasonChecksNotImplemented))
	}
}

// frontmatterFixes gives the fixed words of a fix that suits every case of a reason (review round 1, L7).
var frontmatterFixes = map[NoticeReason]string{
	ReasonAlias: `quote the value, as in "**/*.ts"`,
}

func (w *walker) recordFrontmatter(path string, text agentText) {
	if problem := text.frontmatter.problem; problem.found() {
		w.notice(NoticeFrontmatterUnparsed, path, NoticeDetail{
			Reason: problem.reason, Line: text.problem.line, Column: text.problem.column, Fix: frontmatterFixes[problem.reason],
		})
		return
	}
	if text.frontmatter.hasApplyTo {
		w.recordApplyTo(path, text)
	}
}

// recordApplyTo adds path's entry to facts.apply_to, unless it would take the list past max_apply_to_bytes: then it,
// and every entry after it, is left out, with one limit-reached notice where the first was (consensus panel round 11,
// Q22). Entries are charged in path order, so the cut never depends on the order the FS lists names in. A path costs
// the bytes of its own name and the bytes its file's values were counted at once, and nothing is copied for an entry
// left out, so a fan of links to one file costs little past the cut (review round 2, R2-H1).
func (w *walker) recordApplyTo(path string, text agentText) {
	if !w.applyToCut {
		size := applyToPathBytes(path) + text.applyToBytes
		if size <= w.limits.MaxApplyToBytes-w.applyToBytes {
			w.applyToBytes += size
			w.applyTo = append(w.applyTo, applyToFact(path, text.frontmatter.applyTo))
			return
		}
		w.applyToCut = true
		w.notice(NoticeLimitReached, path, NoticeDetail{Limit: "max_apply_to_bytes", Value: w.limits.MaxApplyToBytes})
	}
	w.applyTo = append(w.applyTo, ApplyToFact{Path: path, Values: []RepositoryText{}, LeftOut: true})
}

// applyToFact is path's entry, with its own copy of the values, which every path to the file shares.
func applyToFact(path string, values applyToValues) ApplyToFact {
	fact := ApplyToFact{Path: path, Values: slices.Clone(values.values), ValuesLeftOut: values.leftOut}
	if fact.Values == nil {
		fact.Values = []RepositoryText{}
	}
	return fact
}
