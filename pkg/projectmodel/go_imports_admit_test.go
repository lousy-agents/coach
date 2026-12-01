package projectmodel

import (
	"errors"
	"io/fs"
	"sync"
	"testing"

	"golang.org/x/mod/modfile"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// sourceBytes is the size of every file numberedGoFiles makes.
func sourceBytes(snapshot fs.FS, name string) int64 {
	content, _ := fs.ReadFile(snapshot, name)
	return int64(len(content))
}

func TestAdmitGoSourcesStopsAtTheFirstFileThatPassesTheByteBudgetNotAtOneThatReachesIt(t *testing.T) {
	snapshot, names := numberedGoFiles(6)
	size := sourceBytes(snapshot, names[0])

	atBudget, truncatedAtBudget := admitGoSources(snapshot, names, GoBudgets{MaxInputBytes: 3 * size})
	pastBudget, truncatedPast := admitGoSources(snapshot, names, GoBudgets{MaxInputBytes: 3*size - 1})

	if len(atBudget) != 3 || !truncatedAtBudget {
		t.Errorf("a budget of exactly three files admitted %d and truncated %v, want 3 and true", len(atBudget), truncatedAtBudget)
	}
	if len(pastBudget) != 2 || !truncatedPast {
		t.Errorf("a budget one byte short of three files admitted %d and truncated %v, want 2 and true", len(pastBudget), truncatedPast)
	}
}

type unreadableSource struct {
	fs.FS
	name string
}

func (f unreadableSource) ReadFile(name string) ([]byte, error) {
	if name == f.name {
		return nil, errors.New("the object is missing")
	}
	return fs.ReadFile(f.FS, name)
}

func TestAdmitGoSourcesAdmitsAFileItCannotReadWithoutCountingBytesForIt(t *testing.T) {
	inner, names := numberedGoFiles(4)
	size := sourceBytes(inner, names[1])
	snapshot := unreadableSource{FS: inner, name: names[0]}

	admitted, truncated := admitGoSources(snapshot, names, GoBudgets{MaxInputBytes: 3 * size})

	if len(admitted) != 4 || truncated {
		t.Fatalf("admitted %d files and truncated %v, want the unreadable file and the three that fit, and no truncation", len(admitted), truncated)
	}
	if admitted[0].readErr == nil {
		t.Errorf("the unreadable file was admitted with no error")
	}
}

func TestAnalyzeGoSourcesDoesNotAnalyseAFileItCouldNotRead(t *testing.T) {
	inner, names := numberedGoFiles(5)
	snapshot := unreadableSource{FS: inner, name: names[2]}
	var analysed []string
	var mu sync.Mutex

	analyzeGoSources(snapshot, func(path string, _ []byte) ([]semantics.ImportFeature, error) {
		mu.Lock()
		defer mu.Unlock()
		analysed = append(analysed, path)
		return nil, nil
	}, 3, names, map[string]*modfile.File{}, map[string][]string{}, map[string]string{}, GoBudgets{}, sourceScope{})

	if len(analysed) != 4 {
		t.Errorf("%d files were analysed, want the 4 that could be read: %v", len(analysed), analysed)
	}
	for _, path := range analysed {
		if path == names[2] {
			t.Errorf("the file that could not be read was analysed")
		}
	}
}
