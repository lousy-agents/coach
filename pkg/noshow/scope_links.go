package noshow

import "path"

// linkableFiles and linkableFolders are the places where an agent looks for its files and where a repository often keeps a
// link instead, to a file or a folder that several agents share. A run looks at each, whatever file it was given.
var (
	linkableFiles   = []string{"CLAUDE.md", ".github/copilot-instructions.md"}
	linkableFolders = []string{".claude/rules", ".claude/commands"}
)

// nameLinksTo also names the paths at such places that lead to the file real, so that the run decides it as a full run does,
// at the path where that gives its findings (consensus round 33, Q1).
func (w *walker) nameLinksTo(real string) {
	for _, path := range w.linksTo(real) {
		if w.scope.looked[path] || w.scope.asked[path] {
			continue
		}
		switch entry := w.lookFor(path); entry.state {
		case lookedFile:
			w.name(path, entry)
		case lookedCycle:
			w.nameThroughCycle(path)
		}
	}
}

// linksTo returns the paths at such places that lead to the file real by a link.
func (w *walker) linksTo(real string) []string {
	if w.links == nil {
		return nil
	}
	found := []string{}
	for _, path := range w.placesFor(real) {
		if path == real {
			continue
		}
		if target, ok := w.lookBehind(path); ok && target.status == EdgeOK && target.real == real {
			found = append(found, path)
		}
	}
	return found
}

// placesFor returns the paths at such places where a link to the file real would be.
func (w *walker) placesFor(real string) []string {
	places := append([]string{}, linkableFiles...)
	if isMarkdownPath(real) {
		places = append(places, w.placesInLinkedFolders(real)...)
	}
	return places
}

// placesInLinkedFolders returns the paths that real has where such a place is a link to a folder above it.
func (w *walker) placesInLinkedFolders(real string) []string {
	places := []string{}
	if baseName(real) == skillFileName && folderOf(real) != "." {
		places = append(places, joinRepoPath(".claude/skills", joinRepoPath(baseName(folderOf(real)), skillFileName)))
	}
	for _, place := range linkableFolders {
		folder, ok := w.lookBehind(place)
		if ok && folder.mode.IsDir() && folder.real != place && (folder.real == "." || isBelow(real, folder.real)) {
			places = append(places, path.Join(place, below(real, folder.real)))
		}
	}
	return places
}
