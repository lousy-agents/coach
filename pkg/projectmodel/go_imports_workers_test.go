package projectmodel

import (
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"golang.org/x/mod/modfile"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// concurrencyProbe is an analysis that waits for want calls to be in flight at once, so that a loop that analyses
// one file at a time is seen to analyse at most one, and gives up waiting after 300 ms rather than hang.
type concurrencyProbe struct {
	want     int
	mu       sync.Mutex
	inFlight int
	peak     int
	arrived  chan struct{}
	once     sync.Once
}

func newConcurrencyProbe(want int) *concurrencyProbe {
	return &concurrencyProbe{want: want, arrived: make(chan struct{})}
}

func (p *concurrencyProbe) analyze(path string, _ []byte) ([]semantics.ImportFeature, error) {
	p.mu.Lock()
	p.inFlight++
	if p.inFlight > p.peak {
		p.peak = p.inFlight
	}
	if p.inFlight >= p.want {
		p.once.Do(func() { close(p.arrived) })
	}
	p.mu.Unlock()

	select {
	case <-p.arrived:
	case <-time.After(300 * time.Millisecond):
	}

	p.mu.Lock()
	p.inFlight--
	p.mu.Unlock()
	return []semantics.ImportFeature{{Path: "import-of-" + path}}, nil
}

func numberedGoFiles(count int) (fs.FS, []string) {
	snapshot := fstest.MapFS{}
	var names []string
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("pkg/p%02d/p.go", i)
		snapshot[name] = &fstest.MapFile{Data: []byte(fmt.Sprintf("package p%02d\n", i))}
		names = append(names, name)
	}
	return snapshot, names
}

func TestAnalyzeGoSourcesAnalysesAsManyFilesAtOnceAsItHasWorkers(t *testing.T) {
	for _, workers := range []int{1, 4} {
		snapshot, names := numberedGoFiles(8)
		probe := newConcurrencyProbe(workers)

		analyzeGoSources(snapshot, probe.analyze, workers, names, map[string]*modfile.File{}, map[string][]string{}, map[string]string{}, GoBudgets{})

		if probe.peak != workers {
			t.Errorf("with %d workers, %d files were analysed at once, want %d", workers, probe.peak, workers)
		}
	}
}

func TestAnalyzeGoSourcesReportsFilesAndEdgesInTheOrderOfTheFileList(t *testing.T) {
	snapshot, names := numberedGoFiles(12)
	probe := newConcurrencyProbe(4)

	files, edges, _, _, _, _ := analyzeGoSources(snapshot, probe.analyze, 4, names, map[string]*modfile.File{}, map[string][]string{}, map[string]string{}, GoBudgets{})

	for i, name := range names {
		if files[i].Path != name {
			t.Errorf("file %d = %q, want %q", i, files[i].Path, name)
		}
		if want := "import-of-" + name; edges[i].To != want {
			t.Errorf("edge %d goes to %q, want %q", i, edges[i].To, want)
		}
	}
}

func TestAnalyzeGoSourcesWithNoWorkerCountUsesOneWorkerPerCPU(t *testing.T) {
	snapshot, names := numberedGoFiles(8)
	want := min(runtime.GOMAXPROCS(0), len(names))
	probe := newConcurrencyProbe(want)

	analyzeGoSources(snapshot, probe.analyze, 0, names, map[string]*modfile.File{}, map[string][]string{}, map[string]string{}, GoBudgets{})

	if probe.peak != want {
		t.Errorf("%d files were analysed at once with no worker count, want %d (one per CPU, no more files than there are)", probe.peak, want)
	}
}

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
	}, 3, names, map[string]*modfile.File{}, map[string][]string{}, map[string]string{}, GoBudgets{})

	if len(analysed) != 4 {
		t.Errorf("%d files were analysed, want the 4 that could be read: %v", len(analysed), analysed)
	}
	for _, path := range analysed {
		if path == names[2] {
			t.Errorf("the file that could not be read was analysed")
		}
	}
}

func TestAnalyzeAdmittedGoSourcesLetsGoOfABytesOnceItIsAnalysed(t *testing.T) {
	snapshot, names := numberedGoFiles(4)
	admitted, _ := admitGoSources(snapshot, names, GoBudgets{})

	analyzeAdmittedGoSources(admitted, func(string, []byte) ([]semantics.ImportFeature, error) { return nil, nil }, 2)

	for _, source := range admitted {
		if source.content != nil {
			t.Errorf("%s still holds its bytes after it was analysed", source.path)
		}
	}
}
