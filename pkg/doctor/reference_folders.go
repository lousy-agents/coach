package doctor

// referenceFolder is a folder a file's references are read from: its path, and the real folder that path leads to.
type referenceFolder struct {
	path, real string
}

// referenceFolders returns the folder of the real file, as an import resolves from, and the folder of each path the rule
// reads it at when a link makes that another one, in path order (consensus panel round 19, Q2).
func (w *walker) referenceFolders(real string) []referenceFolder {
	own := folderOf(real)
	folders := []referenceFolder{{path: own, real: own}}
	listed := map[string]bool{own: true}
	for _, path := range w.references.paths[real] {
		at := folderOf(path)
		if listed[at] || !w.tick() {
			continue
		}
		listed[at] = true
		if target, ok := w.resolveImportTarget(".", at); ok && target.mode.IsDir() {
			folders = append(folders, referenceFolder{path: at, real: target.real})
		}
	}
	return folders
}
