package doctor_test

import (
	"io/fs"
	"sync"
	"testing/fstest"
)

// hookedFS calls hook before an operation op on the name at, then reads from the tree, so a spec can make one call
// panic or cancel the run at a chosen point. It counts every listing and Lstat by name.
type hookedFS struct {
	tree    fstest.MapFS
	op, at  string
	hook    func()
	mu      sync.Mutex
	listed  map[string]int
	lstated map[string]int
}

func newHookedFS(tree fstest.MapFS, op, at string, hook func()) *hookedFS {
	return &hookedFS{tree: tree, op: op, at: at, hook: hook, listed: map[string]int{}, lstated: map[string]int{}}
}

func (h *hookedFS) before(op, name string) {
	if op == h.op && name == h.at && h.hook != nil {
		h.hook()
	}
}

func (h *hookedFS) Open(name string) (fs.File, error) {
	h.before("open", name)
	return h.tree.Open(name)
}

func (h *hookedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	h.mu.Lock()
	h.listed[name]++
	h.mu.Unlock()
	h.before("readdir", name)
	return h.tree.ReadDir(name)
}

func (h *hookedFS) ReadLink(name string) (string, error) {
	h.before("readlink", name)
	return h.tree.ReadLink(name)
}

func (h *hookedFS) Lstat(name string) (fs.FileInfo, error) {
	h.mu.Lock()
	h.lstated[name]++
	h.mu.Unlock()
	h.before("lstat", name)
	return h.tree.Lstat(name)
}

func panicWith(value string) func() { return func() { panic(value) } }

// oddEntry is a directory entry a broken FS lists: its Name or Type panics, as a bug in the FS can make it.
type oddEntry struct {
	name                 string
	panicName, panicType bool
}

func (o oddEntry) Name() string {
	if o.panicName {
		panic("Name boom")
	}
	return o.name
}

func (oddEntry) IsDir() bool { return false }

func (o oddEntry) Type() fs.FileMode {
	if o.panicType {
		panic("Type boom")
	}
	return 0
}

func (oddEntry) Info() (fs.FileInfo, error) { return nil, fs.ErrInvalid }

// typedEntry is a directory entry with any name and type.
type typedEntry struct {
	name string
	mode fs.FileMode
}

func (t typedEntry) Name() string             { return t.name }
func (t typedEntry) IsDir() bool              { return t.mode.IsDir() }
func (t typedEntry) Type() fs.FileMode        { return t.mode.Type() }
func (typedEntry) Info() (fs.FileInfo, error) { return nil, fs.ErrInvalid }

// nilLstatFS answers Lstat on the name at with no FileInfo and no error, as a broken FS can.
type nilLstatFS struct {
	fstest.MapFS
	at string
}

func (n nilLstatFS) Lstat(name string) (fs.FileInfo, error) {
	if name == n.at {
		return nil, nil
	}
	return n.MapFS.Lstat(name)
}

func (n nilLstatFS) ReadLink(name string) (string, error) { return n.MapFS.ReadLink(name) }
