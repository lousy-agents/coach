package projectmodel

import (
	"context"
	"crypto/sha256"
	"sync"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// GoAnalysisMemo remembers the imports of Go source bytes for the BuildGoModel calls of one run, so that the two
// sides of a diff or worktree scan, which hold almost the same files, parse each distinct file once.
//
// An entry is keyed on the bytes and nothing else: a path that holds other bytes in the other revision, as a
// working-tree file that git converted on checkout does, is a different entry, and the same bytes at another path
// are the same one, since the imports and their positions are in the bytes and each caller builds its own edges
// from the path it read them at. Only an analysis that succeeded is reused, so a file that does not parse is
// analysed, and reported, by every call that reads it. Calls on several goroutines that hold the same bytes wait
// for the first one's analysis instead of repeating it.
//
// A memo belongs to calls that build their analyzers alike; BuildGoModel always does.
type GoAnalysisMemo struct {
	mu       sync.Mutex
	entries  map[[sha256.Size]byte]*memoEntry
	analyses int
	reused   int
}

// memoEntry is one distinct bytes' analysis; ready is closed when the first call that held them has finished.
type memoEntry struct {
	ready   chan struct{}
	imports []semantics.ImportFeature
	ok      bool
}

// NewGoAnalysisMemo returns an empty memo for one run.
func NewGoAnalysisMemo() *GoAnalysisMemo {
	return &GoAnalysisMemo{entries: map[[sha256.Size]byte]*memoEntry{}}
}

// Analyses is how many files were analysed, whether the analysis succeeded or not; a file that took the analysis
// of bytes already analysed is not counted.
func (m *GoAnalysisMemo) Analyses() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.analyses
}

// Reused is how many files took the analysis of bytes already analysed.
func (m *GoAnalysisMemo) Reused() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reused
}

// goImports returns the imports of content, from memo when it holds the bytes, else from analyzer; memo may be nil.
func goImports(memo *GoAnalysisMemo, analyzer *semantics.Analyzer, path string, content []byte) ([]semantics.ImportFeature, error) {
	if memo == nil {
		return analyzedImports(analyzer, path, content)
	}
	claim := memo.claim(sha256.Sum256(content))
	if claim.first {
		imports, err := analyzedImports(analyzer, path, content)
		claim.entry.settle(imports, err)
		return imports, err
	}
	<-claim.entry.ready
	if claim.entry.ok {
		memo.countReuse()
		return claim.entry.imports, nil
	}
	memo.countAnalysis()
	return analyzedImports(analyzer, path, content)
}

func analyzedImports(analyzer *semantics.Analyzer, path string, content []byte) ([]semantics.ImportFeature, error) {
	result, err := analyzer.AnalyzeBytes(context.Background(), semantics.FileInput{
		Path:     path,
		Language: semantics.LanguageGo,
		Content:  content,
	})
	if err != nil {
		return nil, err
	}
	return result.Imports, nil
}

// memoClaim is the entry of some bytes, and whether the caller is the first to hold them and so analyses them.
type memoClaim struct {
	entry *memoEntry
	first bool
}

func (m *GoAnalysisMemo) claim(key [sha256.Size]byte) memoClaim {
	m.mu.Lock()
	defer m.mu.Unlock()
	if entry, ok := m.entries[key]; ok {
		return memoClaim{entry: entry}
	}
	entry := &memoEntry{ready: make(chan struct{})}
	m.entries[key] = entry
	m.analyses++
	return memoClaim{entry: entry, first: true}
}

// settle records the first call's analysis and lets the calls that wait for it go on.
func (e *memoEntry) settle(imports []semantics.ImportFeature, err error) {
	e.imports, e.ok = imports, err == nil
	close(e.ready)
}

func (m *GoAnalysisMemo) countReuse() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reused++
}

func (m *GoAnalysisMemo) countAnalysis() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.analyses++
}
