package projectmodel

import "io/fs"

// admittedGoSource is a file of the list that the budgets let in: its bytes, or the error that reading it gave.
type admittedGoSource struct {
	path    string
	content []byte
	readErr error
}

// admitGoSources reads allFiles in order and stops, with truncated true, at the first file that the budgets do
// not admit. A file that cannot be read is admitted, with its error, and counts as a file but adds no bytes.
func admitGoSources(snapshot fs.FS, allFiles []string, budgets GoBudgets) (admitted []admittedGoSource, truncated bool) {
	var bytesAdmitted int64
	for _, f := range allFiles {
		if budgets.MaxInputFiles > 0 && len(admitted) >= budgets.MaxInputFiles {
			return admitted, true
		}
		content, err := fs.ReadFile(snapshot, f)
		if err != nil {
			admitted = append(admitted, admittedGoSource{path: f, readErr: err})
			continue
		}
		if budgets.MaxInputBytes > 0 && bytesAdmitted+int64(len(content)) > budgets.MaxInputBytes {
			return admitted, true
		}
		bytesAdmitted += int64(len(content))
		admitted = append(admitted, admittedGoSource{path: f, content: content})
	}
	return admitted, false
}
