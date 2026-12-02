package projectmodel

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

// linkedFS is a snapshot that records which of its entries are symbolic links, as revisionfs does.
type linkedFS struct {
	fstest.MapFS
	links map[string]bool
}

func (l linkedFS) IsSymlink(name string) bool { return l.links[name] }

func TestALinkRefusalNamesTheShallowestLinkOnThePath(t *testing.T) {
	view := refuseSymlinks(linkedFS{MapFS: fstest.MapFS{}, links: map[string]bool{"a": true, "a/b": true}})

	refused, ok := firstRefusal(view, func(snapshot fs.FS) bool {
		_, err := snapshot.Open("a/b/c.json")
		return err == nil
	})

	if !ok || refused.link != "a" {
		t.Fatalf("refused = %+v, ok = %v, want link a", refused, ok)
	}
}

func TestAResolutionThatFailsWithoutRunningIntoALinkIsNoRefusal(t *testing.T) {
	view := refuseSymlinks(linkedFS{MapFS: fstest.MapFS{}, links: map[string]bool{}})

	if refused, ok := firstRefusal(view, func(fs.FS) bool { return false }); ok {
		t.Fatalf("firstRefusal = %+v, want none", refused)
	}
}

// For "..", the analyzer reads a linked package.json as the link's text and stops there, so falling back to the parent's
// tsconfig.json, which the refusing view would do, is not a read.
func TestAParentExtendsThatRunsIntoALinkedPackageJSONIsRefused(t *testing.T) {
	view := refuseSymlinks(linkedFS{
		MapFS: fstest.MapFS{
			"pkg/app/tsconfig.json": {Data: []byte(`{"extends":".."}`)},
			"pkg/tsconfig.json":     {Data: []byte(`{}`)},
			"pkg/package.json":      {Data: []byte(`../real/package.json`)},
		},
		links: map[string]bool{"pkg/package.json": true},
	})

	refusals := extendsRefusals(view, "pkg/app/tsconfig.json")

	if len(refusals) != 1 || refusals[0].cause.Message != `pkg/app/tsconfig.json reaches ".." through the symbolic link pkg/package.json, which Coach does not follow; this configuration was not read` {
		t.Fatalf("refusals = %+v", refusals)
	}
}
