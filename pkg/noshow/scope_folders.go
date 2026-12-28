package noshow

import "slices"

// lookedState is what a scoped run found at a path.
type lookedState int8

const (
	// lookedOpen is a folder that the walk would enter, and lookedFile a file that it would admit, or that an agent loads
	// by its name although git ignores it.
	lookedOpen lookedState = iota
	lookedFile
	lookedMissing
	lookedIgnored
	lookedSkipped
	// lookedCycle is a path through a link that leads to a folder it lies in.
	lookedCycle
	// lookedNoticed is one that a notice says enough about.
	lookedNoticed
)

// scopeFolder is a folder on the way to a path of a scoped run. chain and linked are those of ignoredFolder, and copied is
// the chain that copyDir gets, nil where no link leads to the folder.
type scopeFolder struct {
	walkDir
	state   lookedState
	ignored bool
	linked  bool
	chain   []string
	copied  []string
}

// folderFor returns the folder at path, decided as the walk decides it: by its ignore rules, the skipped names, max_depth
// and where its links lead. It reads the .gitignore of each folder on the way and lists none, where the FS can tell links
// apart (DR-21).
func (w *walker) folderFor(path string) scopeFolder {
	if folder, found := w.scope.folders[path]; found {
		return folder
	}
	if w.stopped {
		return scopeFolder{state: lookedNoticed}
	}
	folder := scopeFolder{walkDir: walkDir{path: ".", real: "."}, chain: []string{"."}}
	if path != "." {
		folder = w.enterScopeFolder(w.folderFor(folderOf(path)), path)
	}
	if folder.state == lookedOpen && !folder.ignored {
		frames, ok := w.ancestorFrames(folder.walkDir)
		folder.ignore = frames
		if !ok {
			folder.state = lookedNoticed
		}
	}
	w.scope.folders[path] = folder
	return folder
}

func (w *walker) enterScopeFolder(above scopeFolder, path string) scopeFolder {
	if above.state != lookedOpen {
		return above
	}
	entry := w.entryIn(above, path)
	folder := scopeFolder{
		walkDir: walkDir{path: path, real: entry.real, depth: above.depth + 1, ignore: above.ignore},
		state:   entry.state, ignored: entry.ignored, linked: entry.linked,
	}
	switch {
	case entry.state == lookedFile:
		folder.state = lookedMissing
	case entry.state != lookedOpen:
	case w.tooDeep(above.walkDir, path):
		folder.state = lookedNoticed
	default:
		folder.chain = append(slices.Clip(above.chain), entry.real)
		switch {
		case above.copied != nil:
			folder.copied = append(slices.Clip(above.copied), entry.real)
		case entry.linked:
			folder.copied = []string{above.real, entry.real}
		}
	}
	return folder
}
