package doctor

import "strings"

// outsideLink reports a link at path that leads out of the tree, as reason says. Where a coding agent loads a file at
// path or below it, what the agent reads goes unchecked, so the run is incomplete (consensus panel round 22, Q1.9).
func (w *walker) outsideLink(path string, reason NoticeReason) {
	detail := reasonDetail(reason)
	if w.spec.mayHoldAgentFiles(path, shapeLink) {
		detail.HarnessLoads, detail.NeedsApproval = true, holdsClaudeRules(path)
	}
	w.notice(NoticeSymlinkOutsideRoot, path, detail)
}

// holdsClaudeRules reports a .claude/rules folder or a path below one, at any depth. Those are the files Claude Code asks
// for approval of before it loads them from outside the repository; it loads a CLAUDE.md or AGENTS.md there unasked.
func holdsClaudeRules(path string) bool {
	return strings.Contains("/"+path+"/", "/.claude/rules/")
}
