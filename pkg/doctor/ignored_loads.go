package doctor

import "io/fs"

// ignoredLoads is what the run keeps of the files that an agent loads by name and that the ignore rules leave out
// (consensus panel round 22, Q1.8).
type ignoredLoads struct {
	// pending are the entries the walk and the copies left out, in the order they met them.
	pending []ignoredEntry
	// files are the files found at them and below them. No list of the tree's files holds them.
	files []walkedFile
	// paths holds the paths of files, once they are checked.
	paths map[string]bool
	// noticeAt is where the walk's ignored-agent-file notice for each path stands among its notices.
	noticeAt map[string]int
}

// ignoredEntry is an entry that the ignore rules keep out of the walk, though an agent loads it by its name or looks
// for such files in it.
type ignoredEntry struct {
	path, real string
	mode       fs.FileMode
	in         ignoredFolder
}

// ignoredFolder is a folder such an entry lies in. chain holds the real folders it was reached through, its own last, and
// linked marks one reached through a link.
type ignoredFolder struct {
	dir    walkDir
	chain  []string
	linked bool
}

func (f ignoredFolder) entry(name string, mode fs.FileMode) ignoredEntry {
	return ignoredEntry{path: joinRepoPath(f.dir.path, name), real: joinRepoPath(f.dir.real, name), mode: mode, in: f}
}

// noteIgnored keeps the entry of dir by that name, which an ignore rule leaves out, when an agent may load it all the
// same.
func (w *walker) noteIgnored(dir walkDir, name string, shape entryShape) {
	if mayLoadByName(joinRepoPath(dir.path, name), shape) {
		w.ignoredLoads.pending = append(w.ignoredLoads.pending, ignoredFolder{dir: dir, chain: []string{dir.real}}.entry(name, 0))
	}
}

// mayLoadByName reports an entry that a coding agent loads because of the names in its path alone, without asking git,
// or a folder or link where it looks for such files.
func mayLoadByName(path string, shape entryShape) bool {
	return shape != shapeFolder && isLoadedByFileName(path) || shape != shapeFile && holdsFilesLoadedByName(path)
}

// isLoadedByFileName reports the path of Claude Code's memory files and rules, and of Codex's AGENTS.md and
// AGENTS.override.md.
func isLoadedByFileName(path string) bool {
	name := baseName(path)
	return name == agentsName || name == "AGENTS.override.md" || isClaudeMemoryFile(path)
}

// holdsFilesLoadedByName reports a folder where Claude Code looks for such files: a .claude folder, a .claude/rules
// folder and every folder below that.
func holdsFilesLoadedByName(path string) bool {
	return baseName(path) == ".claude" || holdsClaudeRules(path)
}
