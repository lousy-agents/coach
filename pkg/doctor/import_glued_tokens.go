package doctor

import (
	"strings"
	"unicode/utf8"
)

// mayGlueImport reports whether an @ right after before may start a path all the same. Within the path of another token,
// only a character beyond ASCII tells the two apart.
func mayGlueImport(before []byte, inPath bool) bool {
	last, _ := utf8.DecodeLastRune(before)
	return mayGlue(before) && (!inPath || last >= utf8.RuneSelf)
}

// takeGlued keeps the @ at start as one that Claude Code reads no import at, when a path follows it.
func (p *passageTokens) takeGlued(start, to int) {
	end := p.gluedEnd(start+1, min(to, start+1+maxImportTargetBytes))
	if p.charge(end-start) && startsPath(p.text[start+1:end]) {
		p.glued = append(p.glued, tokenSpan{start: start, end: end, toEnd: end, readIn: plainReading, isGlued: true})
	}
}

// gluedEnd returns where the path that starts at from ends: as any path does, or at the next @ that may start one, so that
// no two of them hold the same text.
func (p *passageTokens) gluedEnd(from, to int) int {
	end := from
	for end < to && (p.text[end] != '@' || !mayGlueImport(p.text[from:end], false)) {
		size := pathStep(p.text[end:to])
		if size == 0 {
			break
		}
		end += size
	}
	return end
}

// addAside keeps the token at span, which is no import to Claude Code for the reason aside, when its text starts as the path
// of a file does and no other in the file names the same.
func (s *importScan) addAside(aside EdgeStatus, prose markdownProse, span tokenSpan) {
	path := prose.text[span.start+1 : span.end]
	s.charge(len(path))
	token := importToken{aside: aside, readIn: span.readIn, starts: pathStarts(path, true)}
	if aside == EdgeInHTML {
		token.starts = append(token.starts, bareStart(path, true)...)
	}
	if len(token.starts) == 0 {
		return
	}
	token.target = token.starts[0].name
	named := asideNames{aside: aside, starts: token.startNames()}
	if s.asides[named] {
		return
	}
	s.asides[named] = true
	s.found.tokens = append(s.found.tokens, s.placed(token, prose, span.start, span.end))
}

// asideNames are the paths that a token of one kind names.
type asideNames struct {
	aside  EdgeStatus
	starts string
}

// startNames joins the names of the token's starts, which no name holds a NUL byte of.
func (t importToken) startNames() string {
	names := make([]string, 0, len(t.starts))
	for _, start := range t.starts {
		names = append(names, start.name)
	}
	return strings.Join(names, "\x00")
}
