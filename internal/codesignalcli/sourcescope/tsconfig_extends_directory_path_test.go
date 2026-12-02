package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

// The project analysis reads the git tree, where a symlink is only its link text, so a directory in the middle of a
// field's path that is a symlink holds nothing it can read. Source scope has to agree, whether the link leads out of the
// snapshot (a host path whose existence must not change the answer) or stays inside it.
func TestDirectoryTSConfigTargetNeverReadsThroughASymlinkedDirectoryInTheFieldPath(t *testing.T) {
	cases := []struct {
		name   string
		target func(snapshot, outside string) string
	}{
		{"a link to a directory outside the snapshot", func(_, outside string) string { return outside }},
		{"a link to a directory inside the snapshot", func(snapshot, _ string) string { return filepath.Join(snapshot, "real") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snapshot, directory, outside := boundaryFixture(t)
			writeManifest(t, filepath.Join(directory, "package.json"), `{"tsconfig":"./linkdir/custom.json"}`)
			writeManifest(t, filepath.Join(snapshot, "real", "custom.json"), "{}")
			if err := os.Symlink(tc.target(snapshot, outside), filepath.Join(directory, "linkdir")); err != nil {
				t.Fatal(err)
			}

			expectTarget(t, snapshot, directory, filepath.Join(directory, "tsconfig.json"))
		})
	}
}
