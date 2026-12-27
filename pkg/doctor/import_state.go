package doctor

// importState is what the import checks build: the edges in the order they were followed, the real files reached, and
// the notices the checks gave.
type importState struct {
	edges []importEdge
	// files are the real files reached, in the order they are read, and reached is where each stands in it. The first
	// read of them are read.
	files   []importReach
	reached map[string]int
	read    int
	// again are files that a shorter way was found to, and pastKeptOut is set while the checks go through keptOut.
	again       []int
	pastKeptOut bool
	// loadedAt lists, for each real file Claude Code loads itself, the paths it loads it at, in path order, and
	// loadedPaths holds every such path.
	loadedAt    map[string][]string
	loadedPaths map[string]bool
	// excludedPaths holds those of them that claudeMdExcludes keeps Claude Code from loading, and roots the files it
	// does load by itself, in path order, then those it turned out to load once their folder's memory files were followed.
	// The first sureRoots of roots are those that load whatever is imported.
	excludedPaths map[string]bool
	roots         []walkedFile
	sureRoots     int
	// keptOut are the AGENTS.md files that Claude Code goes through and does not load, and takes what they import for read
	// all the same (goThroughKeptOut).
	keptOut []walkedFile
	// mayKeepOut holds the folders with, or that may have, an AGENTS.md that is kept out, or may be, above one that loads.
	mayKeepOut map[string]bool
	// cut is set once max_edges left out an import, and hidesWays when the walk may have missed a file that has some.
	cut, hidesWays bool
	// asides holds the edges recorded that have an aside.
	asides map[asideNamed]bool
	// soft holds what the edges recorded name that text keeps from loading and that may be no file: one for each says enough.
	soft map[asideNamed]bool
	// opened are the edges that a scoped run took out since a file it did not read may change what they are.
	opened []importEdge
	// asideLeftOutAt is the file whose edge would have been one more than the run keeps of those, once there is one.
	asideLeftOutAt string
	// order is how Claude Code goes through the files, once placeImports has found it.
	order   importOrder
	notices []Notice
	noticed map[string]bool
}

// importReach is a real file the import checks read at path. hop is how many imports below an import root it is by the
// shortest way, or -1 when only an AGENTS.md that is kept out leads to it, and way the same with such ways among them.
type importReach struct {
	path, real string
	hop, way   int
	// firstEdge and endEdge are where its imports stand among the edges.
	firstEdge, endEdge int
}

func newImportState(notices []Notice) importState {
	return importState{
		reached: map[string]int{}, asides: map[asideNamed]bool{}, soft: map[asideNamed]bool{}, loadedAt: map[string][]string{}, noticed: map[string]bool{},
		loadedPaths: map[string]bool{}, excludedPaths: map[string]bool{}, notices: notices,
	}
}

// reach queues real, unless it is reached already, to be read at path, way imports from a file Claude Code goes through.
// One that this way is shorter to is followed again, since what it imports may now be near enough to load.
func (s *importState) reach(path, real string, way int) {
	hop := way
	if s.pastKeptOut {
		hop = -1
	}
	at, reached := s.reached[real]
	if !reached {
		s.reached[real] = len(s.files)
		s.files = append(s.files, importReach{path: path, real: real, hop: hop, way: way})
		return
	}
	file := &s.files[at]
	if hop >= 0 && (file.hop < 0 || hop < file.hop) {
		file.hop = hop
	}
	if way < file.way {
		file.way = way
		s.again = append(s.again, at)
	}
}
