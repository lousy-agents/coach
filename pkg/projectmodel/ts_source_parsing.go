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
	parsing := &concurrentParse{analyzer: analyzer, sources: sources, results: make([]error, len(sources))}
	queue := make(chan int)
	for range goWorkerCount(0, len(sources)) {
		parsing.group.Add(1)
		go parsing.work(queue)
	}
	for i := range sources {
		queue <- i
	}
	close(queue)
	parsing.group.Wait()
	return parsing.results
}

// concurrentParse is the parse of a list of sources by a pool of workers, each result at the position of its source.
type concurrentParse struct {
	analyzer *semantics.Analyzer
	sources  []projectbridge.ProjectFile
	results  []error
	group    sync.WaitGroup
}

func (p *concurrentParse) work(queue <-chan int) {
	defer p.group.Done()
	for i := range queue {
		p.results[i] = parseTypeScriptSource(p.analyzer, p.sources[i])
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
