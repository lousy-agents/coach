package projectmodel

import (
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
// one file at a time is seen to analyse at most one, and gives up waiting after 300 ms rather than hang. Once want
// calls are in flight it holds them a little longer, so that a pool with more workers than asked for shows them.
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
		time.Sleep(30 * time.Millisecond)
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

		analyzeGoSources(snapshot, probe.analyze, workers, names, map[string]*modfile.File{}, map[string][]string{}, map[string]string{}, GoBudgets{}, sourceScope{})

		if probe.peak != workers {
			t.Errorf("with %d workers, %d files were analysed at once, want %d", workers, probe.peak, workers)
		}
	}
}

func TestAnalyzeGoSourcesReportsFilesAndEdgesInTheOrderOfTheFileList(t *testing.T) {
	snapshot, names := numberedGoFiles(12)
	probe := newConcurrencyProbe(4)

	files, edges, _, _, _, _, _ := analyzeGoSources(snapshot, probe.analyze, 4, names, map[string]*modfile.File{}, map[string][]string{}, map[string]string{}, GoBudgets{}, sourceScope{})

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

	analyzeGoSources(snapshot, probe.analyze, 0, names, map[string]*modfile.File{}, map[string][]string{}, map[string]string{}, GoBudgets{}, sourceScope{})

	if probe.peak != want {
		t.Errorf("%d files were analysed at once with no worker count, want %d (one per CPU, no more files than there are)", probe.peak, want)
	}
}
