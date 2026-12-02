package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

// The project analysis reads the git tree, where a symlink is only its link text, so a directory in the middle of a
// field's path that is a symlink holds nothing it can read. Source scope has to agree, whether the link leads out of the
// snapshot (a host path whose existence must not change the answer) or stays inside it.
func expectLinkedDirectoryNotFollowed(t *testing.T, linkTarget func(snapshot, outside string) string) {
	t.Helper()
	snapshot, directory, outside := boundaryFixture(t)
	writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":"./linkdir/custom.json"}`)
	writeManifest(t, filepath.Join(snapshot, "real", "custom.json"), "{}")
	if err := os.Symlink(linkTarget(snapshot, outside), filepath.Join(directory, "linkdir")); err != nil {
		t.Fatal(err)
	}

	expectTarget(t, snapshot, directory, filepath.Join(directory, "tsconfig.json"))
}

func TestDirectoryTSConfigTargetNeverReadsThroughALinkToADirectoryOutsideTheSnapshot(t *testing.T) {
	expectLinkedDirectoryNotFollowed(t, func(_, outside string) string { return outside })
}

func TestDirectoryTSConfigTargetNeverReadsThroughALinkToADirectoryInsideTheSnapshot(t *testing.T) {
	expectLinkedDirectoryNotFollowed(t, func(snapshot, _ string) string { return filepath.Join(snapshot, "real") })
}

// The directory's own tsconfig.json is read as a field's target is: a symlink holds only link text for the project
// analysis, so a tsconfig.json that is one, in the directory or above it, is no config.
func TestDirectoryTSConfigTargetIsNoConfigWhenTheDirectorysTSConfigIsASymlink(t *testing.T) {
	snapshot, directory, _ := boundaryFixture(t)
	writeManifest(t, filepath.Join(snapshot, "real", "tsconfig.json"), "{}")
	if err := os.Remove(filepath.Join(directory, "tsconfig.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(snapshot, "real", "tsconfig.json"), filepath.Join(directory, "tsconfig.json")); err != nil {
		t.Fatal(err)
	}

	expectTarget(t, snapshot, directory, "")
}
