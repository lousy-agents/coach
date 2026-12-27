package doctor

// ignoreAnswer says whether git ignores a path that a check asks about.
type ignoreAnswer int8

const (
	notIgnored ignoreAnswer = iota
	gitIgnores
	// ignoreUnknown is a path the run could not decide, since max_ignore_steps is used up or a .gitignore on the way cannot
	// be used. A notice says which.
	ignoreUnknown
)

// ignoreFateOf reports whether an ignore rule matches target, a path in the tree where nothing is, or a folder
// above it, with the rules the walk applies: the .gitignore of each folder above it, the exclude content the caller
// gave, or the caller's matcher. A folder that is not there is matched as a folder, and target itself as a file and as
// a folder, since nothing says which it would be. A verdict the run's end cut short counts for nothing.
//
// A limit that stopped the walk does not stop this check, as it does not stop the others (askDespiteStop).
func (w *walker) ignoreFateOf(target string) missingFate {
	fate := missingUnexplained
	if !w.askDespiteStop(func() { fate = w.readFateOf(target) }) {
		return missingUndecided
	}
	return fate
}

func (w *walker) readFateOf(target string) missingFate {
	above := w.folderAbove(target)
	switch {
	case above.undecided:
		return missingUndecided
	case above.excused:
		return missingIgnored
	case above.unasked, !w.mayAskAbout(target):
		return missingUnexplained
	case w.ignore.mode == ignoreBuiltin:
		return w.ignore.builtin.fateOf(above.ignore, target)
	case w.ignored(above.ignore, target, false), w.ignored(above.ignore, target, true):
		return missingIgnored
	}
	return missingUnexplained
}

// ignoreAnswerFor returns whether git ignores one of the real paths reals, each matched as a file, as git matches a link,
// whether or not something is there. A folder above one is matched as a folder. Like ignoreFateOf, it answers also when the
// walk stopped early.
func (w *walker) ignoreAnswerFor(reals ...string) ignoreAnswer {
	answer := notIgnored
	for _, real := range reals {
		switch w.ignoreAnswerOf(real) {
		case gitIgnores:
			return gitIgnores
		case ignoreUnknown:
			answer = ignoreUnknown
		}
	}
	return answer
}

func (w *walker) ignoreAnswerOf(real string) ignoreAnswer {
	answer := notIgnored
	decided := w.askDespiteStop(func() {
		above := w.folderAbove(real)
		switch {
		case above.undecided:
			answer = ignoreUnknown
		case above.excused, !above.unasked && w.mayAskAbout(real) && w.ignored(above.ignore, real, false):
			answer = gitIgnores
		}
	})
	if !decided {
		return ignoreUnknown
	}
	return answer
}
