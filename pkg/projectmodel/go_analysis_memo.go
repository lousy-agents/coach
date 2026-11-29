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
// from the path it read them at. Only an analysis that succeeded is stored, so a file that does not parse is
// analysed, and reported, by every call that reads it.
//
// A memo belongs to calls that build their analyzers alike; BuildGoModel always does.
type GoAnalysisMemo struct {
	mu       sync.Mutex
	imports  map[[sha256.Size]byte][]semantics.ImportFeature
	analyses int
	reused   int
}

// NewGoAnalysisMemo returns an empty memo for one run.
func NewGoAnalysisMemo() *GoAnalysisMemo {
	return &GoAnalysisMemo{imports: map[[sha256.Size]byte][]semantics.ImportFeature{}}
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
	key := sha256.Sum256(content)
	if imports, ok := memo.recall(key); ok {
		return imports, nil
	}
	imports, err := analyzedImports(analyzer, path, content)
	memo.record(key, imports, err)
	return imports, err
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

func (m *GoAnalysisMemo) recall(key [sha256.Size]byte) ([]semantics.ImportFeature, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	imports, ok := m.imports[key]
	if ok {
		m.reused++
	}
	return imports, ok
}

func (m *GoAnalysisMemo) record(key [sha256.Size]byte, imports []semantics.ImportFeature, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.analyses++
	if err == nil {
		m.imports[key] = imports
	}
}
