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

// The project analysis reads the git tree, where a symlink is only its link text, so the sidecar stops at a field's target
// that is one and unresolves the extends. Source scope stops there too: falling back to the directory's tsconfig.json would
// label files by a config the sidecar never reads.
func TestDirectoryTSConfigTargetIsNoConfigWhenTheFieldTargetIsASymlink(t *testing.T) {
	for name, field := range map[string]string{
		"a name that ends in .json":        "./linked.json",
		"a name that takes .json after it": "./linked",
	} {
		snapshot, directory, _ := boundaryFixture(t)
		writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":"`+field+`"}`)
		writeManifest(t, filepath.Join(directory, "other.json"), "{}")
		if err := os.Symlink(filepath.Join(directory, "other.json"), filepath.Join(directory, "linked.json")); err != nil {
			t.Fatal(err)
		}

		if got := directoryTSConfigTarget(snapshot, directory); got != "" {
			t.Errorf("%s: directoryTSConfigTarget = %q, want no config", name, got)
		}
	}
}

// A candidate that is missing is not a stop: the next candidate is looked at, which is what tsc does.
func TestDirectoryTSConfigTargetMovesToTheNextCandidateWhenTheFieldTargetIsMissing(t *testing.T) {
	snapshot, directory, _ := boundaryFixture(t)
	writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":"./missing.json"}`)

	expectTarget(t, snapshot, directory, filepath.Join(directory, "tsconfig.json"))
}
