package gitrepo

import (
	"fmt"
)

// snapshotWriter writes each object it is handed, within the total.
type snapshotWriter struct {
	root     snapshotDir
	byObject map[string][]snapshotEntry
	total    int64
	written  int64

	otherFile    int64
	otherTotal   int64
	otherWritten int64

	entry int64
}

// spend counts size bytes against the total and reports whether they fit.
func (w *snapshotWriter) spend(size int64) bool {
	if w.written+size > w.total {
		return false
	}
	w.written += size
	return true
}

// SnapshotTooLargeError is the refusal of a snapshot whose copy would pass the total.
type SnapshotTooLargeError struct{ Total int64 }

func (e *SnapshotTooLargeError) Error() string {
	return fmt.Sprintf("the copy of the source snapshot that the scan needs is larger than %d bytes; --scope all scans without this copy", e.Total)
}

func (w *snapshotWriter) pastTheTotal() error { return &SnapshotTooLargeError{Total: w.total} }

// write writes one object to its paths. Its links were counted before anything was made, so they are written
// whatever is left of the total.
func (w *snapshotWriter) write(oid string, content []byte) error {
	entries := w.byObject[oid]
	files := regularFiles(entries)
	if err := writeEveryPathOf(w.root, linkEntries(entries), content); err != nil {
		return err
	}
	file := w.onDisk(len(content))
	size := file * int64(len(files))
	needed := anyNeedsContent(files)
	if !needed && !w.spendOnOther(int64(len(content)), size) {
		return writePlaceholders(w.root, files)
	}
	if w.spend(size) {
		return writeEveryPathOf(w.root, files, content)
	}
	if needed {
		return w.pastTheTotal()
	}
	return writePlaceholders(w.root, files)
}

func linkEntries(entries []snapshotEntry) []snapshotEntry {
	var links []snapshotEntry
	for _, entry := range entries {
		if entry.mode == modeSymlink {
			links = append(links, entry)
		}
	}
	return links
}

// onDisk is what a file of length bytes counts for. An empty one takes no block.
func (w *snapshotWriter) onDisk(length int) int64 {
	if length == 0 {
		return 0
	}
	return max(int64(length), w.entry)
}

// spendOnOther counts a file no analyzer reads against the limits on such files and reports whether it fits.
func (w *snapshotWriter) spendOnOther(file, allPaths int64) bool {
	if file > w.otherFile || w.otherWritten+allPaths > w.otherTotal {
		return false
	}
	w.otherWritten += allPaths
	return true
}

func writeEveryPathOf(root snapshotDir, entries []snapshotEntry, content []byte) error {
	for _, entry := range entries {
		if err := writeSnapshotEntry(root, entry, content); err != nil {
			return err
		}
	}
	return nil
}

// writePlaceholders writes a zero-length file at each path of a blob whose bytes are dropped. A symbolic
// link has no such form (its content is its target), and a link is never large, so it is left out.
func writePlaceholders(root snapshotDir, entries []snapshotEntry) error {
	for _, entry := range entries {
		if entry.mode == modeSymlink {
			continue
		}
		if err := writeSnapshotEntry(root, entry, nil); err != nil {
			return err
		}
	}
	return nil
}
