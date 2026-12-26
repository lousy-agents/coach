package doctor

import (
	"slices"
	"strings"
)

// importSessions are the ways Claude Code goes through the files it loads by itself (Claude Code 2.1.358). At the start
// of a session it goes through the root's memory files and rules. Then, and each time it reads a file in a folder below
// the root, it goes through what else it loads, remembering nothing of what it read before: the root's AGENTS.md files,
// the memory files and rules of each folder from the one below the root down to that one, and those folders' AGENTS.md
// files. So a file counts at the fewest hops any of these ways meets it.
type importSessions struct {
	memory, agents loadPlaces
}

// loadPlaces are the files Claude Code loads for each folder.
type loadPlaces map[string]*folderLoads

// folderLoads are the files Claude Code loads for one folder, by their place in the order: first, second, third and
// rules are CLAUDE.md, .claude/CLAUDE.md, CLAUDE.local.md and what is in .claude/rules, or AGENTS.md and
// .claude/AGENTS.md. It loads the rules in the order the file system lists them, which the run does not know.
type folderLoads struct {
	first, second, third, rules []int
	// keptOut marks AGENTS.md files that a session reads and does not load.
	keptOut bool
}

func (w *walker) newImportSessions() importSessions {
	sessions := importSessions{memory: loadPlaces{}, agents: loadPlaces{}}
	for _, root := range w.imports.roots {
		sessions.add(root.path, w.imports.reached[root.real])
	}
	for _, file := range w.imports.keptOut {
		sessions.add(file.path, w.imports.reached[file.real])
		dir, _ := agentsFolder(file.path)
		sessions.agents.at(dir).keptOut = true
	}
	return sessions
}

// add places the file at path, which stands at index file in importState.files. A .claude folder is itself a folder below
// the root, so its CLAUDE.md has two places.
func (s importSessions) add(path string, file int) {
	folder, name := folderOf(path), baseName(path)
	above := folderOf(folder)
	inClaude := baseName(folder) == ".claude"
	if holder, isRule := rulesHolder(path); isRule {
		loads := s.memory.at(holder)
		loads.rules = append(loads.rules, file)
	}
	switch name {
	case "CLAUDE.md":
		s.memory.at(folder).first = []int{file}
		if inClaude {
			s.memory.at(above).second = []int{file}
		}
	case "CLAUDE.local.md":
		s.memory.at(folder).third = []int{file}
	case agentsName:
		if inClaude {
			s.agents.at(above).second = []int{file}
		} else {
			s.agents.at(folder).first = []int{file}
		}
	}
}

func (p loadPlaces) at(folder string) *folderLoads {
	loads, found := p[folder]
	if !found {
		loads = &folderLoads{}
		p[folder] = loads
	}
	return loads
}

// rulesHolder returns the folder whose .claude/rules folder the file at path is below.
func rulesHolder(path string) (string, bool) {
	before, _, found := strings.Cut("/"+path, "/.claude/rules/")
	if !found {
		return "", false
	}
	if before == "" {
		return ".", true
	}
	return before[1:], true
}

// atStart is the order of the root's memory files, and below that of a folder below the root.
func (f folderLoads) atStart() [][]int { return [][]int{f.first, f.second, f.rules, f.third} }
func (f folderLoads) below() [][]int   { return [][]int{f.first, f.second, f.third, f.rules} }

// belowRoot returns the folders of places but the root, each right before those below it.
func (p loadPlaces) belowRoot() []string {
	folders := []string{}
	for folder := range p {
		if folder != "." {
			folders = append(folders, folder)
		}
	}
	slices.SortFunc(folders, func(a, b string) int { return strings.Compare(a+"/", b+"/") })
	return folders
}
