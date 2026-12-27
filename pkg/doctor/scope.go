package doctor

import "slices"

// runScope is what a scoped run covers, nil in a full run, and what it learns that a full run has no need for.
type runScope struct {
	// paths are Input.Paths, sorted, each once.
	paths []string
	// asked holds the same paths.
	asked map[string]bool
	// named holds the files the run was asked about, by path, and by the real file behind it. The other files it admits are
	// only there to tell what Claude Code does with these.
	named, reals map[string]bool
	// unwalked are the files at paths that the walk leaves out.
	unwalked     []walkedFile
	folders      map[string]scopeFolder
	looked       map[string]bool
	readSettings bool
	// holders are the named files that hold an import, and holderAt the place of each among them, by its real path.
	holders  []importHolder
	holderAt map[string]int
	// listed holds the folders of rules whose files the run admitted, commands whether a file is a command or skill that it
	// was not asked about, and skillCommands the SKILL.md files in each folder of commands, so that none is worked out twice.
	listed, commands map[string]bool
	skillCommands    map[string][]walkedFile
	open             openRules
	// missing is set when nothing is at one of paths.
	missing bool
	// lost holds each link that leads to no file of the repository, by the path that the run met it at, and namedLost is set
	// when one is at one of paths or above it. lostBehind holds, by where each is read, those that lead to nothing and end the
	// way to one of paths behind a link back up, and passed the links to folders on such a way.
	lost               map[string]lostLink
	namedLost          bool
	lostBehind, passed map[string]bool
}

// lostLink is a link read at real that leads to nothing, out of the repository or, unread, nobody knows where.
type lostLink struct {
	real   string
	isDead bool
}

func newRunScope(paths []string) *runScope {
	if paths == nil {
		return nil
	}
	sorted := slices.Compact(slices.Sorted(slices.Values(paths)))
	asked := make(map[string]bool, len(sorted))
	for _, path := range sorted {
		asked[path] = true
	}
	return &runScope{
		paths: append([]string{}, sorted...), asked: asked, named: map[string]bool{}, reals: map[string]bool{},
		folders: map[string]scopeFolder{}, looked: map[string]bool{}, holderAt: map[string]int{},
		listed: map[string]bool{}, commands: map[string]bool{}, skillCommands: map[string][]walkedFile{}, lost: map[string]lostLink{}, lostBehind: map[string]bool{}, passed: map[string]bool{},
	}
}

// covers reports a file the run reports about: any in a full run.
func (s *runScope) covers(path string) bool { return s == nil || s.named[path] }

// coversReal reports a real file that a path the run was given leads to: any in a full run.
func (s *runScope) coversReal(real string) bool { return s == nil || s.reals[real] }

// among returns the files of files that the run reports about.
func (s *runScope) among(files []walkedFile) []walkedFile {
	if s == nil {
		return files
	}
	return slices.DeleteFunc(slices.Clone(files), func(file walkedFile) bool { return !s.named[file.path] })
}

// report returns what the report says of the run's scope. skipped are the ids of the custom rules that do not run in it.
func (s *runScope) report(spec specData, skipped []string) Scope {
	if s == nil {
		return Scope{Mode: ScopeFull, Paths: []string{}, RulesSkipped: []string{}}
	}
	for _, c := range spec.Criteria {
		if c.args.fileExists != nil {
			skipped = append(skipped, c.ID)
		}
	}
	slices.Sort(skipped)
	return Scope{Mode: ScopePaths, Paths: slices.Clone(s.paths), RulesSkipped: skipped}
}
