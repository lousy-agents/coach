package doctor_test

import (
	"cmp"
	"io/fs"
	"maps"
	"slices"
	"sync"
	"testing/fstest"
	"time"
)

// sharedFS is a tree whose listings, and nothing else about it, show how a run calls it.
type sharedFS struct {
	recordingFS
	// failing holds the error that listing a folder gives beside its entries, and panicking the folders whose listing panics.
	failing   map[string]error
	panicking map[string]bool
	// repeating are the folders whose listing names every entry twice.
	repeating map[string]bool
	// meeting makes each listing below the root wait until that many are under way, or for a while.
	meeting int
	// taking is how long listing a folder takes, and everyTaking how long it takes for one that taking does not name.
	taking      map[string]time.Duration
	everyTaking time.Duration

	calls    sync.Mutex
	arrived  *sync.Cond
	underWay int
	most     int
}

func newSharedFS(tree fstest.MapFS) *sharedFS {
	s := &sharedFS{recordingFS: recordingFS{tree: tree}}
	s.arrived = sync.NewCond(&s.calls)
	return s
}

// longestWait ends a listing's wait for another that never comes, as in a run that lists one folder at a time.
const longestWait = 100 * time.Millisecond

func (s *sharedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	s.enter(name)
	defer s.leave()
	if s.panicking[name] {
		panic("index out of range [3] with length 3")
	}
	entries, err := s.recordingFS.ReadDir(name)
	if s.repeating[name] {
		entries = append(entries, entries...)
	}
	time.Sleep(cmp.Or(s.taking[name], s.everyTaking))
	if failure := s.failing[name]; failure != nil {
		return entries, &fs.PathError{Op: "readdir", Path: name, Err: failure}
	}
	return entries, err
}

func (s *sharedFS) enter(name string) {
	s.calls.Lock()
	defer s.calls.Unlock()
	s.underWay++
	s.most = max(s.most, s.underWay)
	s.arrived.Broadcast()
	if s.meeting == 0 || name == "." {
		return
	}
	isOver := false
	timer := time.AfterFunc(longestWait, func() {
		s.calls.Lock()
		defer s.calls.Unlock()
		isOver = true
		s.arrived.Broadcast()
	})
	defer timer.Stop()
	for s.most < s.meeting && !isOver {
		s.arrived.Wait()
	}
}

func (s *sharedFS) leave() {
	s.calls.Lock()
	defer s.calls.Unlock()
	s.underWay--
}

// mostAtOnce is how many listings were under way at the same time, at most.
func (s *sharedFS) mostAtOnce() int {
	s.calls.Lock()
	defer s.calls.Unlock()
	return s.most
}

// listingsUnderWay is how many listings have not returned.
func (s *sharedFS) listingsUnderWay() int {
	s.calls.Lock()
	defer s.calls.Unlock()
	return s.underWay
}

// aheadOfTheWalk is tree with a folder "a" that takes long to list, and comes first, so that the readers are done with
// everything they may list before the walk goes on.
func aheadOfTheWalk(tree fstest.MapFS) *sharedFS {
	tree["a/x.ts"] = &fstest.MapFile{}
	s := newSharedFS(tree)
	s.taking = map[string]time.Duration{"a": 50 * time.Millisecond}
	return s
}

func sortedNames(names []string) []string { return slices.Sorted(slices.Values(names)) }

// nestedTree has folders side by side, folders in a row, and an AGENTS.md at the end of each row.
func nestedTree() fstest.MapFS {
	tree := treeOf("AGENTS.md", "src/a.ts")
	for _, team := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		maps.Copy(tree, treeOf("teams/"+team+"/app/src/AGENTS.md", "teams/"+team+"/app/tests/unit/x.ts"))
	}
	return tree
}
