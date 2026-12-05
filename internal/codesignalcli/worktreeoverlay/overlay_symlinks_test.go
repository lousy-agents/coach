package worktreeoverlay_test

import (
	"testing"
	"testing/fstest"

	"github.com/lousy-agents/coach/internal/codesignalcli/worktreeoverlay"
)

// linkedBase is a committed snapshot that names some of its entries as symbolic links, as a revision does.
type linkedBase struct {
	fstest.MapFS
	links map[string]bool
}

func (b linkedBase) IsSymlink(name string) bool { return b.links[name] }

type symlinkRow struct {
	name string
	path string
	want bool
}

func (row symlinkRow) check(links interface{ IsSymlink(string) bool }) func(*testing.T) {
	return func(t *testing.T) {
		if got := links.IsSymlink(row.path); got != row.want {
			t.Fatalf("IsSymlink(%q) = %v, want %v", row.path, got, row.want)
		}
	}
}

func TestOverlayReportsABaseSymlinkOnlyWhereTheBaseEntryIsStillRead(t *testing.T) {
	base := linkedBase{
		MapFS: fstest.MapFS{
			"pkg/tsconfig.json":  {Data: []byte("../real/tsconfig.json")},
			"cfg/tsconfig.json":  {Data: []byte("../real/tsconfig.json")},
			"gone/tsconfig.json": {Data: []byte("../real/tsconfig.json")},
			"real/tsconfig.json": {Data: []byte("{}\n")},
		},
		links: map[string]bool{"pkg/tsconfig.json": true, "cfg/tsconfig.json": true, "gone/tsconfig.json": true},
	}
	disk := newFakeDisk(map[string]diskEntry{"cfg/tsconfig.json": regular("{}\n")})
	overlay, _, err := worktreeoverlay.New(base, []string{"cfg/tsconfig.json", "gone/tsconfig.json"}, disk)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	links := overlay.(interface{ IsSymlink(string) bool })
	for _, row := range []symlinkRow{
		{"a base link that is unchanged", "pkg/tsconfig.json", true},
		{"a link replaced on disk by a regular file", "cfg/tsconfig.json", false},
		{"a link removed from disk", "gone/tsconfig.json", false},
		{"a regular base file", "real/tsconfig.json", false},
	} {
		t.Run(row.name, row.check(links))
	}
}
