package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

// A field that names a path outside the snapshot is never looked up on the host: whether the file is there must not
// change the answer, or a repository could probe the host's paths.
func TestDirectoryTSConfigTargetNeverLooksUpAFieldTargetOutsideTheSnapshot(t *testing.T) {
	snapshot, directory, outside := boundaryFixture(t)
	writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":"../../outside/custom.json"}`)
	if _, err := os.Stat(filepath.Join(outside, "custom.json")); err != nil {
		t.Fatal(err)
	}

	expectTarget(t, snapshot, directory, filepath.Join(directory, "tsconfig.json"))
}

// A field that names the snapshot root is only the root's tsconfig.json: neither a file called "..json" in it nor "<root>.json"
// beside it is read.
func TestDirectoryTSConfigTargetReadsOnlyTheRootsTSConfigForAFieldThatNamesTheRoot(t *testing.T) {
	snapshot, directory, _ := boundaryFixture(t)
	writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":".."}`)
	writeManifest(t, snapshot+".json", "{}")
	writeManifest(t, filepath.Join(snapshot, "..json"), "{}")

	expectTarget(t, snapshot, directory, filepath.Join(snapshot, "tsconfig.json"))
}

func TestDirectoryTSConfigTargetNeverReadsAFieldTargetUnderNodeModules(t *testing.T) {
	snapshot, directory, _ := boundaryFixture(t)
	writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":"./node_modules/pkg"}`)
	writeManifest(t, filepath.Join(directory, "node_modules", "pkg.json"), "{}")

	expectTarget(t, snapshot, directory, filepath.Join(directory, "tsconfig.json"))
}

func TestDirectoryTSConfigTargetNeverReadsAFieldTargetThatIsASymlink(t *testing.T) {
	snapshot, directory, _ := boundaryFixture(t)
	writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":"./linked.json"}`)
	writeManifest(t, filepath.Join(directory, "other.json"), "{}")
	if err := os.Symlink(filepath.Join(directory, "other.json"), filepath.Join(directory, "linked.json")); err != nil {
		t.Fatal(err)
	}

	expectTarget(t, snapshot, directory, filepath.Join(directory, "tsconfig.json"))
}
