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

func (w *snapshotWriter) pastTheTotal() error {
	return fmt.Errorf("the files the scan reads from the source snapshot are larger than %d bytes; --scope all scans without this copy", w.total)
}

func (w *snapshotWriter) write(oid string, content []byte) error {
	entries := w.byObject[oid]
	file := w.onDisk(len(content))
	size := file * int64(len(entries))
	needed := anyNeedsContent(entries)
	if !needed && !w.spendOnOther(int64(len(content)), size) {
		return writePlaceholders(w.root, entries)
	}
	if w.spend(size) {
		return writeEveryPathOf(w.root, entries, content)
	}
	if needed {
		return w.pastTheTotal()
	}
	return writePlaceholders(w.root, entries)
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
