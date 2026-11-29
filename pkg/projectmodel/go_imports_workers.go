package projectmodel

import (
	"runtime"
	"sync"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// goImportsFunc returns the imports of one Go source, or the error that analysing it returned.
type goImportsFunc func(path string, content []byte) ([]semantics.ImportFeature, error)

// goFileImports is the result of analysing one admitted file.
type goFileImports struct {
	imports []semantics.ImportFeature
	err     error
}

// analyzeAdmittedGoSources analyses every admitted file that was read, on up to workers goroutines, and returns the
// results at the positions of the files, so that the order of the results does not depend on the order the workers
// finish in. A file's bytes are let go once it is analysed.
func analyzeAdmittedGoSources(admitted []admittedGoSource, analyze goImportsFunc, workers int) []goFileImports {
	results := make([]goFileImports, len(admitted))
	queue := make(chan int)
	var group sync.WaitGroup
	for range goWorkerCount(workers, len(admitted)) {
		group.Add(1)
		go func() {
			defer group.Done()
			for i := range queue {
				results[i].imports, results[i].err = analyze(admitted[i].path, admitted[i].content)
				admitted[i].content = nil
			}
		}()
	}
	for i, source := range admitted {
		if source.readErr == nil {
			queue <- i
		}
	}
	close(queue)
	group.Wait()
	return results
}

// goWorkerCount is the number of workers for jobs files: the requested number, one per CPU when it is not positive,
// and never more than there are files.
func goWorkerCount(requested, jobs int) int {
	if requested <= 0 {
		requested = runtime.GOMAXPROCS(0)
	}
	return max(1, min(requested, jobs))
}
