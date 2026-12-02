//go:build unix

package sourcescope

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestDirectoryTSConfigTargetNeverOpensAPackageJSONThatIsNotARegularFile(t *testing.T) {
	snapshot, directory, _ := boundaryFixture(t)
	if err := syscall.Mkfifo(filepath.Join(directory, "package.json"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := make(chan string, 1)
	go func() { got <- directoryTSConfigTarget(snapshot, directory) }()
	select {
	case target := <-got:
		if want := filepath.Join(directory, "tsconfig.json"); target != want {
			t.Errorf("directoryTSConfigTarget = %q, want %q", target, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("directoryTSConfigTarget blocked opening a FIFO named package.json")
	}
}
