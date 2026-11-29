package codesignalcli

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

func emptyRootsCoverage() projectmodel.Coverage {
	return projectmodel.Coverage{Complete: true, Counts: map[string]int{"roots_seen": 0, "files_seen": 0}}
}

func TestGoModulesAboveEmptyRootsAreTheGoModFilesAboveEachRoot(t *testing.T) {
	file := &fstest.MapFile{Data: []byte("module example.com/app\n")}
	for name, tc := range map[string]struct {
		files fstest.MapFS
		roots []string
		want  []string
	}{
		"one at the repository root":               {fstest.MapFS{"go.mod": file}, []string{"pkg"}, []string{"go.mod"}},
		"nearest first":                            {fstest.MapFS{"go.mod": file, "svc/go.mod": file}, []string{"svc/pkg"}, []string{"svc/go.mod", "go.mod"}},
		"one shared by two roots is named once":    {fstest.MapFS{"go.mod": file}, []string{"pkg/a", "pkg/b"}, []string{"go.mod"}},
		"a root spelled with a leading dot":        {fstest.MapFS{"go.mod": file}, []string{"./pkg"}, []string{"go.mod"}},
		"none above":                               {fstest.MapFS{"pkg/a.go": file}, []string{"pkg"}, nil},
		"the repository root has nothing above it": {fstest.MapFS{"go.mod": file}, []string{"."}, nil},
		"a directory named go.mod is not a module": {fstest.MapFS{"go.mod/x": file}, []string{"pkg"}, nil},
		"a root with a trailing slash is the root, not the directory above it": {fstest.MapFS{"pkg/go.mod": file}, []string{"pkg/"}, nil},
		"a go.mod under the root is not above it":                              {fstest.MapFS{"pkg/go.mod": file}, []string{"pkg"}, nil},
		"a go.mod beside the root is not above it":                             {fstest.MapFS{"lib/go.mod": file}, []string{"pkg"}, nil},
		"the roots of two modules name each module once":                       {fstest.MapFS{"a/go.mod": file, "b/go.mod": file}, []string{"a/x", "b/y"}, []string{"a/go.mod", "b/go.mod"}},
	} {
		t.Run(name, func(t *testing.T) {
			got := goModulesAboveEmptyRoots(tc.files, emptyRootsCoverage(), tc.roots)

			if !slices.Equal(got, tc.want) {
				t.Errorf("goModulesAboveEmptyRoots(%v) = %v, want %v", tc.roots, got, tc.want)
			}
		})
	}
}

type unreadableTree struct{ t *testing.T }

func (u unreadableTree) Open(name string) (fs.File, error) {
	u.t.Errorf("the snapshot was read (%q) though a module was found, or the coverage is already incomplete", name)
	return nil, errors.New("not readable")
}

func TestGoModulesAboveRootsAreNotLookedForWhenTheRootsHoldAModuleOrTheCoverageIsIncomplete(t *testing.T) {
	for name, coverage := range map[string]projectmodel.Coverage{
		"files seen":                  {Complete: true, Counts: map[string]int{"roots_seen": 1, "files_seen": 2}},
		"a module with no Go file":    {Complete: true, Counts: map[string]int{"roots_seen": 1, "files_seen": 0}},
		"coverage already incomplete": {Complete: false, Counts: map[string]int{"roots_seen": 0, "files_seen": 0}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := goModulesAboveEmptyRoots(unreadableTree{t}, coverage, []string{"pkg"}); got != nil {
				t.Errorf("found %v, want none", got)
			}
		})
	}
}
