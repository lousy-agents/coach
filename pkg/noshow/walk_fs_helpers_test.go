package noshow_test

import (
	"cmp"
	"context"
	"io/fs"
	"slices"
	"sync"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/gomega"
)

// emptyFolder is a folder with nothing in it.
var emptyFolder = &fstest.MapFile{Mode: fs.ModeDir}

// link is a MapFS entry for a symbolic link whose text is target.
func link(target string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(target), Mode: fs.ModeSymlink}
}

// treeOf builds a MapFS holding an empty file at each path.
func treeOf(paths ...string) fstest.MapFS {
	tree := fstest.MapFS{}
	for _, p := range paths {
		tree[p] = &fstest.MapFile{}
	}
	return tree
}

// reversedListingFS lists every directory in reverse name order, as an FS that does not sort its listings may.
type reversedListingFS struct{ fstest.MapFS }

func (r reversedListingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := r.MapFS.ReadDir(name)
	slices.Reverse(entries)
	return entries, err
}

// recordingFS records the name of every access, so a spec can tell what the run read, and which names it opened.
type recordingFS struct {
	tree     fstest.MapFS
	mu       sync.Mutex
	accessed []string
	opens    []string
	lists    []string
}

func (r *recordingFS) record(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.accessed = append(r.accessed, name)
}

func (r *recordingFS) Open(name string) (fs.File, error) {
	r.record(name)
	r.mu.Lock()
	r.opens = append(r.opens, name)
	r.mu.Unlock()
	return r.tree.Open(name)
}

func (r *recordingFS) opened() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.opens)
}

func (r *recordingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	r.record(name)
	r.mu.Lock()
	r.lists = append(r.lists, name)
	r.mu.Unlock()
	return r.tree.ReadDir(name)
}

// listed returns the folders the run listed, in order.
func (r *recordingFS) listed() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.lists)
}

func (r *recordingFS) ReadLink(name string) (string, error) {
	r.record(name)
	return r.tree.ReadLink(name)
}

func (r *recordingFS) Lstat(name string) (fs.FileInfo, error) {
	r.record(name)
	return r.tree.Lstat(name)
}

// cancellingAtFS cancels the run's context when the run lists the directory at, as a cancel landing mid-walk does.
type cancellingAtFS struct {
	fstest.MapFS
	at     string
	cancel context.CancelFunc
}

func (c cancellingAtFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == c.at {
		c.cancel()
	}
	return c.MapFS.ReadDir(name)
}

// panickingBelowRootFS panics when the run lists the directory at, as a caller's FS with a bug deep in the tree does.
type panickingBelowRootFS struct {
	fstest.MapFS
	at string
}

func (p panickingBelowRootFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == p.at {
		panic("index out of range [3] with length 3")
	}
	return p.MapFS.ReadDir(name)
}

// runListing runs with Input.ListFiles set, so the report lists every admitted file in facts.files.
func runListing(in noshow.Input) noshow.Report {
	in.ListFiles = true
	return runOnce(in)
}

func notice(code noshow.NoticeCode, path string, incomplete bool, detail noshow.NoticeDetail) noshow.Notice {
	return noshow.Notice{Code: code, Path: path, Incomplete: incomplete, Detail: detail}
}

func reason(r noshow.NoticeReason) noshow.NoticeDetail { return noshow.NoticeDetail{Reason: r} }

func limitReached(path, limit string, value int64) noshow.Notice {
	return notice(noshow.NoticeLimitReached, path, true, noshow.NoticeDetail{Limit: limit, Value: value})
}

func expectNotices(report noshow.Report, want ...noshow.Notice) {
	Expect(report.Notices).To(Equal(append([]noshow.Notice{}, want...)))
	for _, finding := range report.Findings {
		Expect(finding.RuleID).NotTo(BeElementOf(noticeRuleIDs(want)), "notices are never findings (AC-3.6)")
	}
}

// noticeRuleIDs names each notice's code as a built-in rule id would, which no finding may carry.
func noticeRuleIDs(notices []noshow.Notice) []string {
	ids := []string{"noshow/"}
	for _, notice := range notices {
		ids = append(ids, "noshow/"+string(notice.Code))
	}
	return ids
}

// extraEntriesFS adds entries to one folder's listing, the root's unless at names another, that no well-behaved FS
// lists: a name that is not one path segment, or a name listed twice.
type extraEntriesFS struct {
	fstest.MapFS
	extra []fs.DirEntry
	// first lists the extra entries before the real ones instead of after them.
	first bool
	at    string
}

func (e extraEntriesFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := e.MapFS.ReadDir(name)
	switch {
	case name != cmp.Or(e.at, "."):
	case e.first:
		entries = append(slices.Clone(e.extra), entries...)
	default:
		entries = append(entries, e.extra...)
	}
	return entries, err
}

// namedEntry is a directory entry for a regular file with any name.
type namedEntry string

func (n namedEntry) Name() string             { return string(n) }
func (namedEntry) IsDir() bool                { return false }
func (namedEntry) Type() fs.FileMode          { return 0 }
func (namedEntry) Info() (fs.FileInfo, error) { return nil, fs.ErrInvalid }

// cancellingOpenFS cancels the run's context when the run opens the file at, as a cancel landing while agent files
// are checked does.
type cancellingOpenFS struct {
	fstest.MapFS
	at     string
	cancel context.CancelFunc
}

func (c cancellingOpenFS) Open(name string) (fs.File, error) {
	if name == c.at {
		c.cancel()
	}
	return c.MapFS.Open(name)
}
