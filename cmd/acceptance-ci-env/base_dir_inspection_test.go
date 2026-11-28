package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
)

// reportedOwner reports a directory as owned by uid whatever its real owner, so the owner clause of judgeBase can be
// exercised without root.
type reportedOwner struct {
	fs.FileInfo
	uid uint32
}

func (o reportedOwner) Sys() any { return &syscall.Stat_t{Uid: o.uid} }

func TestJudgeBase_RefusesADirectoryOwnedByAnotherUser(t *testing.T) {
	base := t.TempDir()
	if err := os.Chmod(base, 0o755); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(base)
	if err != nil {
		t.Fatal(err)
	}
	other := uint32(os.Geteuid()) + 1

	err = judgeBase(base, reportedOwner{FileInfo: info, uid: other})

	want := "the cache root " + base + " is owned by another user than uid " + strconv.Itoa(os.Geteuid())
	if err == nil || err.Error() != want {
		t.Fatalf("judgeBase() = %v, want exactly %q", err, want)
	}
}

func TestOwnedBase_AParentThatIsAFileFailsWithTheInspectionError(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(parent, []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(parent, "cache")

	got, err := baseAt(t, base)

	want := "lstat " + base + ": not a directory"
	if got != "" || err == nil || err.Error() != want {
		t.Fatalf("ownedBase() = %q, %v, want no path and exactly %q", got, err, want)
	}
}
