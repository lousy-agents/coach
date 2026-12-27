package doctor

// checkAgentText reports what the run read at an agent file.
func (w *walker) checkAgentText(file walkedFile, text agentText) {
	path := file.path
	switch {
	case (text.err != nil || text.tooLarge) && w.fileNoticed[path]:
	case text.err != nil:
		w.notice(NoticeUnreadableFile, path, reasonDetail(fileErrorReason(text.err)))
	case text.tooLarge:
		w.notice(NoticeLimitReached, path, NoticeDetail{Limit: "max_file_bytes", Value: w.limits.MaxFileBytes})
	default:
		w.checkReadText(file, text)
	}
}

// checkReadText reports what the text rules found in a file the run read: invalid UTF-8, then what its frontmatter gives
// or keeps the run from reading, and notes what it mentions.
func (w *walker) checkReadText(file walkedFile, text agentText) {
	path := file.path
	if text.invalid.line > 0 {
		w.notice(NoticeInvalidUTF8, path, NoticeDetail{Line: text.invalid.line, Column: text.invalid.column})
	}
	if isMarkdownPath(path) {
		w.recordFrontmatter(file, text)
	}
	if w.mentions.paths[path] {
		w.noteMentions(file, text.mentions)
	}
}

// frontmatterFixes gives the fixed words of a fix that suits every case of a reason (review round 1, L7).
var frontmatterFixes = map[NoticeReason]string{
	ReasonInvalidYAML:     `write each value so that it is valid YAML, in quotes where it holds a special character, as in "**/*.ts"`,
	ReasonNotAMapping:     "write the frontmatter as key: value lines, or start the file with something other than ---",
	ReasonTooLong:         "keep the frontmatter under 65,536 characters",
	ReasonTooManyAliases:  "write each value out where it is used, with no YAML alias",
	ReasonTooDeep:         "write the values with less nesting",
	ReasonLeadingComma:    "put quotes around the value that starts with a comma, or remove the comma",
	ReasonUnsupportedYAML: "write the frontmatter as plain key: value lines, with no character from U+10F700 to U+10F804 in it",
}

// recordFrontmatter reports what the reader of the frontmatter at the agent file path found there.
func (w *walker) recordFrontmatter(file walkedFile, text agentText) {
	read := text.frontmatter.ruleKeys
	switch isLoadedRule := isClaudeRule(file.path) && !w.imports.excludedPaths[file.path]; {
	case w.spec.instructionFormatOf(file.path) == copilotScopedFormat:
		read = text.frontmatter.applyTo
		w.applyTo.record(w, file.path, read.patterns)
		w.keyProblems.note(file, applyToKey, read, w.limits.MaxFindingsPerRule)
	case isLoadedRule:
		w.rulePaths.record(w, file.path, read.patterns)
		w.keyProblems.note(file, rulePathsKey, read, w.limits.MaxFindingsPerRule)
		text.frontmatter.ruleKeys.unmatchable = patternProblems{}
		w.texts[file.real] = text // what is noted is noted for each path to the file, and the findings keep only some of it
	case isClaudeRule(file.path):
		read.at = read.referencesAt
	}
	if read.undecided != "" && read.at.line > 0 {
		w.notice(NoticeFrontmatterUnparsed, file.path, NoticeDetail{
			Reason: read.undecided, Line: read.at.line, Column: read.at.column, Fix: frontmatterFixes[read.undecided],
		})
	}
}
