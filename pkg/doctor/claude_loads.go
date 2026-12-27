package doctor

// agentsName is the one spelling of AGENTS.md that Claude Code reads (DR-5).
const agentsName = "AGENTS.md"

// claudeMemoryNames are the files that Claude Code reads instead of the AGENTS.md of the same folder, or of any folder
// when they are the root's, once one of them gives it text to load.
var claudeMemoryNames = []string{"CLAUDE.md", ".claude/CLAUDE.md", "CLAUDE.local.md"}

// claudeLoads decides which files Claude Code loads by themselves, the roots of the import checks: its memory files, and
// an AGENTS.md or .claude/AGENTS.md where no memory file stands in for it (docs/doctor/spec.md, "Imports"; Claude Code
// 2.1.358; consensus panel round 22, Q1.3, Q1.4). Commands, subagents and skills are not roots. The tree's root stands
// for the folder Claude Code starts in.
type claudeLoads struct {
	w *walker
	// memory holds the memory files the run can read by the paths Claude Code looks for.
	memory map[string]walkedFile
	// unread holds each such path, or .claude folder, where the run saw something it cannot read.
	unread map[string]bool
	// cut holds the folders whose listing the walk could not read whole, where such a name may be missing: one it could
	// not list or cut short, and, where the walk stopped, every folder above too. A scoped run looks for such names as it
	// needs them, so once max_ignore_steps is used up it may have missed one.
	cut map[string]bool
	// throughCycles are the memory files that Claude Code finds below a link to a folder that the link lies in.
	throughCycles []walkedFile
	rulesInCycles []rulesInCycle
	// open holds each folder decided so far, and whether nothing in it stands in for an AGENTS.md.
	open map[string]bool
	// hidesWays is set when the walk did not see everything that may hold such a file.
	hidesWays bool
}

// newClaudeLoads notes what the walk saw at the names that decide. candidates are the files that an agent may load.
func (w *walker) newClaudeLoads(candidates []walkedFile) claudeLoads {
	loads := claudeLoads{w: w, memory: map[string]walkedFile{}, unread: map[string]bool{}, cut: map[string]bool{}, open: map[string]bool{}}
	for _, file := range candidates {
		if name := baseName(file.path); name == "CLAUDE.md" || name == "CLAUDE.local.md" {
			loads.memory[file.path] = file
		}
	}
	if w.scope != nil && w.ignoreWork.spent {
		loads.cut["."] = true
	}
	for _, notice := range w.notices {
		loads.hidesWays = loads.hidesWays || hidesWays(notice)
		switch {
		case stopsWalk(notice):
			loads.cutUpward(notice.Path)
		case notice.Code == NoticeLimitReached || notice.Code == NoticeUnreadableDirectory:
			loads.cut[notice.Path] = true
		case hidesText(notice):
			loads.unread[notice.Path] = true
		}
	}
	for _, link := range w.agentCycles() {
		loads.addThroughCycle(link.path)
	}
	return loads
}

// loads reports whether Claude Code loads the file at path by itself, whatever claudeMdExcludes says of it.
func (c claudeLoads) loads(path string) bool {
	if isClaudeMemoryFile(path) {
		return true
	}
	dir, isAgents := agentsFolder(path)
	return isAgents && c.isOpen(".") && c.isOpen(dir)
}
