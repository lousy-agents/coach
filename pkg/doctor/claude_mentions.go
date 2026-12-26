package doctor

import (
	"slices"
	"strings"
)

// mentionFiles are the files below Below whose names end in Suffix. When one is used, Claude Code loads the files that it
// mentions with @, and reads each path from the folder the session starts in.
type mentionFiles struct {
	Below  string `json:"below"`
	Suffix string `json:"suffix"`
}

// noteMentions notes the first path of each real file behind the Claude Code commands and skills among files, which come
// in path order, before any is read.
func (w *walker) noteMentions(files []walkedFile) {
	w.mentions.firstPaths = map[string]string{}
	for _, file := range files {
		if _, noted := w.mentions.firstPaths[file.real]; !noted && w.spec.isMentionFile(file.path) {
			w.mentions.firstPaths[file.real] = file.path
		}
	}
}

// isMentionFile reports a file whose @ mentions a rule reads.
func (s specData) isMentionFile(path string) bool {
	return slices.ContainsFunc(s.Criteria, func(c criterion) bool {
		return c.args.brokenMention != nil && slices.ContainsFunc(c.args.brokenMention.Files, func(files mentionFiles) bool {
			return isBelow(path, files.Below) && strings.HasSuffix(path, files.Suffix)
		})
	})
}

// findMentions returns the @ mentions in the text of a command or skill from the byte body on, those in code or a comment
// marked hidden. To Claude Code it is one stretch of plain text, code and comments among it (Claude Code 2.1.358).
func findMentions(text []byte, body, maxTokens int, tick func() bool) importTokens {
	scan := importScan{lineCursor: newLineCursor(text), workMeter: workMeter{tick: tick}, maxTokens: maxTokens}
	if !mayHoldImport(text[body:]) {
		scan.charge(len(text) - body)
		return importTokens{}
	}
	plain := findPlainText(text, body, scan.charge)
	prose := newMarkdownProse(text, []proseLines{{start: body, end: len(text)}}, "")
	search := newPassageTokens(prose.text, nil, maxTokens+1, scan.charge)
	for _, span := range search.find(0) {
		if scan.stopped || !scan.tick() {
			return importTokens{}
		}
		kept := len(scan.found.tokens)
		scan.add(prose, span)
		for i := range scan.found.tokens[kept:] {
			scan.found.tokens[kept+i].hidden = !plain.holds(prose.inFile(span.start))
		}
	}
	if len(scan.found.tokens) > maxTokens {
		scan.found = importTokens{tokens: scan.found.tokens[:maxTokens], leftOut: true}
	}
	return scan.found
}
