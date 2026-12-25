package doctor_test

import (
	"io/fs"
	"slices"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

const (
	malformedImport = "doctor/malformed-claude-import"
	unreadImport    = "doctor/unread-claude-import"
	externalImport  = "doctor/external-claude-import"
)

// claudeTree is a tree whose CLAUDE.md holds content, beside the files in more.
func claudeTree(content string, more fstest.MapFS) fstest.MapFS {
	tree := fstest.MapFS{"CLAUDE.md": {Data: []byte(content)}}
	for name, file := range more {
		tree[name] = file
	}
	return tree
}

func file(content string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(content)} }

// subjectsOf returns the subject text of each of report's findings of rule, in report order.
func subjectsOf(report doctor.Report, rule string) []string {
	subjects := []string{}
	for _, finding := range report.Findings {
		if finding.RuleID == rule {
			subjects = append(subjects, finding.Subject.Text)
		}
	}
	return subjects
}

func findingsOf(report doctor.Report, rule string) []doctor.Finding {
	found := []doctor.Finding{}
	for _, finding := range report.Findings {
		if finding.RuleID == rule {
			found = append(found, finding)
		}
	}
	return found
}

// edgeStatuses returns each import edge's target and status, in report order.
func edgeStatuses(report doctor.Report) [][2]string {
	statuses := [][2]string{}
	for _, edge := range report.Facts.Edges {
		statuses = append(statuses, [2]string{edge.Target.Text, string(edge.Status)})
	}
	return statuses
}

// importRecordingFS records the name of every call a run makes to the FS it wraps.
type importRecordingFS struct {
	fsys  linkReadingFS
	mu    *sync.Mutex
	names *[]string
}

func newImportRecordingFS(tree linkReadingFS) importRecordingFS {
	return importRecordingFS{fsys: tree, mu: &sync.Mutex{}, names: &[]string{}}
}

func (r importRecordingFS) record(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	*r.names = append(*r.names, name)
}

func (r importRecordingFS) Open(name string) (fs.File, error) {
	r.record("open:" + name)
	return r.fsys.Open(name)
}

func (r importRecordingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	r.record("readdir:" + name)
	return r.fsys.ReadDir(name)
}

func (r importRecordingFS) Lstat(name string) (fs.FileInfo, error) {
	r.record("lstat:" + name)
	return r.fsys.Lstat(name)
}

func (r importRecordingFS) ReadLink(name string) (string, error) {
	r.record("readlink:" + name)
	return r.fsys.ReadLink(name)
}

// calls returns how many recorded calls are call.
func (r importRecordingFS) calls(call string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, name := range *r.names {
		if name == call {
			count++
		}
	}
	return count
}

// touched reports whether any recorded call named a path that contains part.
func (r importRecordingFS) touched(part string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.ContainsFunc(*r.names, func(name string) bool { return strings.Contains(name, part) })
}

func expectNoFindings(report doctor.Report) {
	ExpectWithOffset(1, report.Findings).To(BeEmpty())
}
