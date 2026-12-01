package projectmodel

import (
	"context"
	"encoding/base64"
	"path"
	"sync"

	"github.com/lousy-agents/coach/internal/projectbridge"
	"github.com/lousy-agents/coach/pkg/semantics"
)

// parseConcurrently returns, at the position of each source, the error parsing it returned.
func parseConcurrently(analyzer *semantics.Analyzer, sources []projectbridge.ProjectFile) []error {
	results := make([]error, len(sources))
	queue := make(chan int)
	var group sync.WaitGroup
	for range goWorkerCount(0, len(sources)) {
		group.Add(1)
		go parseQueued(analyzer, sources, results, queue, &group)
	}
	for i := range sources {
		queue <- i
	}
	close(queue)
	group.Wait()
	return results
}

func parseQueued(analyzer *semantics.Analyzer, sources []projectbridge.ProjectFile, results []error, queue <-chan int, group *sync.WaitGroup) {
	defer group.Done()
	for i := range queue {
		results[i] = parseTypeScriptSource(analyzer, sources[i])
	}
}

func parseTypeScriptSource(analyzer *semantics.Analyzer, source projectbridge.ProjectFile) error {
	content, err := base64.StdEncoding.DecodeString(source.ContentB64)
	if err != nil {
		return err
	}
	language := semantics.LanguageTypeScript
	if path.Ext(source.Path) == ".tsx" {
		language = semantics.LanguageTSX
	}
	_, err = analyzer.AnalyzeBytes(context.Background(), semantics.FileInput{Path: source.Path, Language: language, Content: content})
	return err
}
