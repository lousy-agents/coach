package main

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

func productionGoFilesOfTree(root string) []string {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			paths = append(paths, path)
		}
		return nil
	})
	Expect(err).NotTo(HaveOccurred())
	return paths
}

// toctouEvidenceIn analyses the files on one worker per CPU, because the race detector makes a serial pass over the
// whole tree cost minutes.
func toctouEvidenceIn(paths []string) []string {
	analyzer, err := semantics.NewAnalyzer(semantics.AnalyzerOptions{})
	Expect(err).NotTo(HaveOccurred())
	workers := runtime.NumCPU()
	queue := make(chan string)
	results := make(chan []string, workers)
	for worker := 0; worker < workers; worker++ {
		go func() { results <- toctouEvidenceFrom(analyzer, queue) }()
	}
	for _, path := range paths {
		queue <- path
	}
	close(queue)

	var reported []string
	for worker := 0; worker < workers; worker++ {
		reported = append(reported, <-results...)
	}
	sort.Strings(reported)
	return reported
}

func toctouEvidenceFrom(analyzer *semantics.Analyzer, queue <-chan string) []string {
	var reported []string
	for path := range queue {
		reported = append(reported, toctouEvidenceOf(analyzer, path)...)
	}
	return reported
}

// toctouEvidenceOf reports the evidence of each toctou finding in the file. A file that cannot be read or analysed is
// reported as well, so it cannot hide a race.
func toctouEvidenceOf(analyzer *semantics.Analyzer, path string) []string {
	source, err := os.ReadFile(path)
	if err != nil {
		return []string{path + ": not analysed: " + err.Error()}
	}
	result, err := analyzer.AnalyzeBytes(context.Background(), semantics.FileInput{
		Path: path, Language: semantics.LanguageGo, Content: source,
	})
	if err != nil {
		return []string{path + ": not analysed: " + err.Error()}
	}
	var reported []string
	for _, finding := range result.Findings {
		if finding.Kind == "toctou_check_then_act" {
			reported = append(reported, path+": "+finding.Evidence)
		}
	}
	return reported
}
