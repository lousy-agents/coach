package doctor

import "slices"

// undecidedFiles are the files below Below whose names end in Suffix. Claude Code reads the @ mentions in them when they are
// used, and no documentation says from which folder.
type undecidedFiles struct {
	Below  string `json:"below"`
	Suffix string `json:"suffix"`
}

// noteMentions notes the real files behind the Claude Code commands and skills among files, before any is read.
func (w *walker) noteMentions(files []walkedFile) {
	w.mentions = map[string]bool{}
	for _, file := range files {
		if w.spec.isMentionFile(file.path) {
			w.mentions[file.real] = true
		}
	}
}

// isMentionFile reports a file whose @ mentions the import rules decide only where the files are there.
func (s specData) isMentionFile(path string) bool {
	return slices.ContainsFunc(s.Criteria, func(c criterion) bool {
		return c.args.edgePresent != nil && slices.ContainsFunc(c.args.edgePresent.UndecidedFiles, func(files undecidedFiles) bool {
			return isBelow(path, files.Below) && len(path) >= len(files.Suffix) && path[len(path)-len(files.Suffix):] == files.Suffix
		})
	})
}

// findMentions returns the @ mentions in the text of a command or skill from the byte body on. To Claude Code it is one
// stretch of plain text, code and comments among it (Claude Code 2.1.358).
func findMentions(text []byte, body, maxTokens int, tick func() bool) importTokens {
	scan := importScan{lineCursor: newLineCursor(text), workMeter: workMeter{tick: tick}, maxTokens: maxTokens}
	if !mayHoldImport(text[body:]) {
		scan.charge(len(text) - body)
		return importTokens{}
	}
	prose := newMarkdownProse(text, []proseLines{{start: body, end: len(text)}}, "")
	search := newPassageTokens(prose.text, nil, maxTokens+1, scan.charge)
	for _, span := range search.find(0) {
		if scan.stopped || !scan.tick() {
			return importTokens{}
		}
		scan.add(prose, span)
	}
	scan.found.leftOut = len(scan.found.tokens) > maxTokens
	return scan.found
}

// undecidedMention returns where the first of mentions is that the run cannot decide. Claude Code reads them from the folder
// it starts in, here the root, so one whose file is there is decided. Of any other the run cannot say which file it is meant
// to name. A name that reads as prose is none.
func (w *walker) undecidedMention(mentions importTokens) textPosition {
	for i, token := range mentions.tokens {
		if i == w.maxImportTokens() || w.isUndecidedMention(token) {
			return textPosition{line: token.line, column: token.column}
		}
	}
	return textPosition{}
}

func (w *walker) isUndecidedMention(token importToken) bool {
	target, cause, ok := w.importTokenTarget(".", token)
	if token.uncut != "" && loadsNothing(token.target, target.status) {
		return true
	}
	switch status := target.status; {
	case !ok, cause == causeMarks, status == EdgeOK, status == EdgeNotText, status == EdgeNotRegular:
		return false
	case status == EdgeMissingTarget:
		_, isMeant, _ := w.missingEdge(".", token, importEdge{})
		return isMeant
	case isExternalStatus(status):
		return token.looksLikePath && !w.isAliasOfRoot(token.name())
	}
	return true
}

// isAliasOfRoot reports a name such as @/src/a.ts, whose path after the @/ is there from the root.
func (w *walker) isAliasOfRoot(name string) bool {
	if len(name) < 2 || name[0] != '/' {
		return false
	}
	target, ok := w.resolveImportTarget(".", name[1:])
	return ok && target.status == EdgeOK
}
