package doctor

import "io/fs"

// ignoreFileName is the per-folder ignore file the built-in matcher reads.
const ignoreFileName = ".gitignore"

// ignoreFile is what the run made of one real .gitignore: its patterns, or the notice that says why none apply. It is
// read once per run, however many paths links give its folder (consensus panel Q16), and its notice is reported once,
// at the first path the walk or a copy uses it at; the search behind links reads it without reporting. The zero value
// stands for a folder with no .gitignore git reads.
type ignoreFile struct {
	real  string
	rules ignoreRules
	// problem is the notice's code and detail, with an empty code when it applies normally.
	problem Notice
	// overBudget marks a .gitignore that would take the run's total past max_ignore_bytes: it applies nothing, and the
	// walk or copy that reaches it stops there (consensus panel round 10, Q21).
	overBudget bool
}

// folderIgnoreFile returns the .gitignore of the real folder dir, whose listing is d, or nil when the folder has none
// that git reads: no entry of that name, or a folder or special file of that name, which git applies nothing from and
// the walk reports as it reports any other (consensus panel round 8, Q19 point 3). It reports false when the walk
// must stop.
func (w *walker) folderIgnoreFile(dir string, d *realDir) (ignoreFile, bool) {
	mode, found := listedMode(d, ignoreFileName)
	if !found {
		return ignoreFile{}, true
	}
	return w.ignoreFileWithMode(joinRepoPath(dir, ignoreFileName), mode)
}

func listedMode(d *realDir, name string) (fs.FileMode, bool) {
	for _, entry := range d.entries {
		if entry.name == name {
			return entry.mode, true
		}
	}
	return 0, false
}

// ignoreFileWithMode reads the .gitignore at real, whose type is mode, once per run. A link named .gitignore applies
// nothing, as git 2.32 and later refuse to follow one, and gets a notice that leaves the run complete.
func (w *walker) ignoreFileWithMode(real string, mode fs.FileMode) (ignoreFile, bool) {
	if f, found := w.ignoreFiles[real]; found {
		return f, true
	}
	f := ignoreFile{}
	switch {
	case mode&fs.ModeSymlink != 0:
		f = ignoreFile{real: real, problem: Notice{Code: NoticeIgnoreFileNotApplied, Detail: reasonDetail(ReasonSymlink)}}
	case mode.IsRegular():
		var ok bool
		if f, ok = w.readIgnoreFile(real); !ok {
			return ignoreFile{}, false
		}
	}
	w.ignoreFiles[real] = f
	return f, true
}

// useIgnoreFile reports f's notice, if it has one, at path, the first time the walk or a copy uses it, and reports
// false when f is past max_ignore_bytes, which stops the walk there as max_entries does (consensus panel round 10,
// Q21). The search behind links does not use it: there such a file applies nothing.
func (w *walker) useIgnoreFile(path string, f ignoreFile) bool {
	w.reportIgnoreFile(path, f)
	if f.overBudget {
		w.stopped = true
	}
	return !f.overBudget
}

// reportIgnoreFile reports f's notice, if it has one, at path, the first time the walk or a copy uses it.
func (w *walker) reportIgnoreFile(path string, f ignoreFile) {
	if f.problem.Code == "" || w.ignoreNoticed[f.real] {
		return
	}
	w.ignoreNoticed[f.real] = true
	w.notice(f.problem.Code, path, f.problem.Detail)
	if f.problem.Code == NoticeUnreadableFile || f.problem.Detail.Limit == "max_file_bytes" {
		w.fileNoticed[path] = true
	}
}
