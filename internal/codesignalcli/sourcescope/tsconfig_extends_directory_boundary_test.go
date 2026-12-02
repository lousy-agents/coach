package sourcescope

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// manifestOfSize is a package.json of exactly size bytes whose tsconfig field names custom.json, with the padding before
// the field so a reader that stops early never sees it.
func manifestOfSize(t *testing.T, size int) string {
	t.Helper()
	const prefix, suffix = `{"pad":"`, `","tsconfig":"./custom.json"}`
	padding := size - len(prefix) - len(suffix)
	if padding < 0 {
		t.Fatalf("size %d is smaller than the manifest", size)
	}
	return prefix + strings.Repeat("x", padding) + suffix
}

// boundaryFixture lays out outside/package.json beside a snapshot root that holds dir/{custom.json,tsconfig.json} and
// returns the snapshot root, dir, and the outside directory.
func boundaryFixture(t *testing.T) (snapshot, directory, outside string) {
	t.Helper()
	parent := t.TempDir()
	snapshot = filepath.Join(parent, "snapshot")
	directory = filepath.Join(snapshot, "dir")
	outside = filepath.Join(parent, "outside")
	for _, name := range []string{
		filepath.Join(directory, "custom.json"), filepath.Join(directory, "tsconfig.json"),
		filepath.Join(outside, "custom.json"), filepath.Join(snapshot, "tsconfig.json"),
	} {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return snapshot, directory, outside
}

func writeManifest(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func expectTarget(t *testing.T, snapshot, directory, want string) {
	t.Helper()
	if got := directoryTSConfigTarget(snapshot, directory); got != want {
		t.Errorf("directoryTSConfigTarget = %q, want %q", got, want)
	}
}

func TestDirectoryTSConfigTargetNeverReadsAPackageJSONThroughASymlinkOutOfTheSnapshot(t *testing.T) {
	snapshot, directory, outside := boundaryFixture(t)
	writeManifest(t, filepath.Join(outside, "package.json"), `{"tsconfig":"./custom.json"}`)
	if err := os.Symlink(filepath.Join(outside, "package.json"), filepath.Join(directory, "package.json")); err != nil {
		t.Fatal(err)
	}

	expectTarget(t, snapshot, directory, filepath.Join(directory, "tsconfig.json"))
}

// The project analysis reads the git tree, where a symlink is only its link text, so it never reads a package.json that
// is one. Source scope has to agree or it labels files the project analysis does not list (#1166).
func TestDirectoryTSConfigTargetIgnoresAPackageJSONThatIsASymlinkEvenInsideTheSnapshot(t *testing.T) {
	snapshot, directory, _ := boundaryFixture(t)
	writeManifest(t, filepath.Join(snapshot, "shared", "package.json"), `{"tsconfig":"./custom.json"}`)
	if err := os.Symlink(filepath.Join(snapshot, "shared", "package.json"), filepath.Join(directory, "package.json")); err != nil {
		t.Fatal(err)
	}

	expectTarget(t, snapshot, directory, filepath.Join(directory, "tsconfig.json"))
}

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

func TestDirectoryTSConfigTargetReadsAPackageJSONWhenTheSnapshotRootIsReachedThroughASymlink(t *testing.T) {
	snapshot, directory, _ := boundaryFixture(t)
	writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":"./custom.json"}`)
	link := filepath.Join(filepath.Dir(snapshot), "snapshot-link")
	if err := os.Symlink(snapshot, link); err != nil {
		t.Fatal(err)
	}

	expectTarget(t, link, filepath.Join(link, "dir"), filepath.Join(link, "dir", "custom.json"))
}

func TestDirectoryTSConfigTargetNeverReadsTheParentOfTheSnapshot(t *testing.T) {
	snapshot, _, _ := boundaryFixture(t)
	parent := filepath.Dir(snapshot)
	writeManifest(t, filepath.Join(parent, "package.json"), `{"tsconfig":"./outside/custom.json"}`)

	expectTarget(t, snapshot, parent, filepath.Join(parent, "tsconfig.json"))
}

func TestDirectoryTSConfigTargetReadsAPackageJSONUpToOneMebibyteAndNoFurther(t *testing.T) {
	const limit = 1 << 20
	cases := []struct {
		name string
		size int
		want string
	}{
		{"exactly at the cap is read", limit, "custom.json"},
		{"one byte over the cap is not", limit + 1, "tsconfig.json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snapshot, directory, _ := boundaryFixture(t)
			writeManifest(t, filepath.Join(directory, "package.json"), manifestOfSize(t, tc.size))

			expectTarget(t, snapshot, directory, filepath.Join(directory, tc.want))
		})
	}
}
