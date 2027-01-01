package gitrepo

import (
	"os"
	"path"
)

// writeSnapshot writes the entries below dir. Each blob is read once and written to every path that names
// it. A submodule is a commit of another repository, so it becomes an empty directory. Every write goes
// through one os.Root, so a tree that names a path outside dir, or through a link, is an error and not a
// file written elsewhere.
//
// A blob past the limit on one object is not held. When a path that names it is a file the scan reads, it is
// written to disk a chunk at a time and in full, since go list parses it; otherwise it is a zero-length file
// at each of its paths, so the tree keeps its shape and a //go:embed pattern still finds the file. A blob that
// would pass the total the snapshot may write is not written either way: a zero-length file for a file no
// scan reads, and a refusal for one it does. The files the scan reads are written first, so the total is
// spent on them: it fails the snapshot only when those alone pass it.
func writeSnapshot(repositoryRoot, dir string, entries []snapshotEntry) error {
	return writeSnapshotWith(defaultSnapshotWrite(), repositoryRoot, dir, entries)
}

// snapshotWrite is what writing a snapshot is held to and done with besides the repository and the entries: the most it
// may write in all, counting a blob once for every path that names it, the budget and the child of the git that reads
// the objects, and how a file is created. A real snapshot gets defaultSnapshotWrite. A test hands in a small total or a small
// budget, or a creator whose file fails, so that no package variable is replaced.
type snapshotWrite struct {
	total int64
	// otherFile and otherTotal hold the files no analyzer reads.
	otherFile  int64
	otherTotal int64
	// entry is what a directory, or a file with content, counts for at least.
	entry  int64
	budget snapshotBudget
	child  childBuilder
	create fileCreator
}

func defaultSnapshotWrite() snapshotWrite {
	return snapshotWrite{total: snapshotTotalBytes, otherFile: snapshotOtherFileBytes, otherTotal: snapshotOtherTotalBytes, entry: snapshotEntryBytes, budget: defaultSnapshotBudget(), child: ReadCommandContext, create: createSnapshotFile}
}

// writeSnapshotWith is writeSnapshot held to the limits, and made with the file creator, of write.
func writeSnapshotWith(write snapshotWrite, repositoryRoot, dir string, entries []snapshotEntry) error {
	opened, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = opened.Close() }()
	root := snapshotDir{Root: opened, create: write.create}
	writer := &snapshotWriter{root: root, total: write.total, otherFile: write.otherFile, otherTotal: write.otherTotal, entry: write.entry}
	if !writer.spend(int64(countDirectories(entries)+countLinks(entries)) * writer.entry) {
		return writer.pastTheTotal()
	}
	blobs, err := makeSubmoduleDirectories(opened, entries)
	if err != nil {
		return err
	}
	order, byObject := groupByObject(neededFirst(blobs))
	writer.byObject = byObject
	outcome, err := readObjects(write.child, repositoryRoot, order, write.budget, writer.write, writer.writeLarge)
	if err != nil {
		return err
	}
	for _, oid := range outcome.tooLarge {
		if err := writePlaceholders(root, byObject[oid]); err != nil {
			return err
		}
	}
	if len(outcome.unreadable) > 0 {
		return &ObjectsUnreadableError{Count: len(outcome.unreadable), FirstPath: byObject[outcome.unreadable[0]][0].path, Said: outcome.said}
	}
	if len(outcome.missing) > 0 {
		return &ObjectsNotLocalError{Count: len(outcome.missing), FirstPath: byObject[outcome.missing[0]][0].path}
	}
	return nil
}

// countDirectories is how many directories writing entries makes. A submodule's entry is a directory itself.
func countDirectories(entries []snapshotEntry) int {
	made := map[string]bool{}
	for _, entry := range entries {
		dir := entry.path
		if entry.mode != modeGitlink {
			dir = path.Dir(dir)
		}
		for ; dir != "." && !made[dir]; dir = path.Dir(dir) {
			made[dir] = true
		}
	}
	return len(made)
}

// countLinks is how many symbolic links entries holds. Each is always written: a link left out changes what a
// tsconfig that extends through it inherits.
func countLinks(entries []snapshotEntry) int {
	links := 0
	for _, entry := range entries {
		if entry.mode == modeSymlink {
			links++
		}
	}
	return links
}
