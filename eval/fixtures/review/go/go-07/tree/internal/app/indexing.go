// Package app holds the use cases: building an index and searching it.
package app

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"

	"example.com/readingroom/internal/domain"
)

// Source is a folder of documents.
type Source interface {
	// List returns the names of all files, relative to the folder.
	List(ctx context.Context) ([]string, error)
	Read(name string) (domain.Document, error)
}

// Catalog keeps an index between two runs.
type Catalog interface {
	Save(*domain.Index) error
	Load() (*domain.Index, error)
}

// Summary tells what became of the files of one run.
type Summary struct {
	Indexed int
	Words   int
	Missing []string
}

// Indexer builds the index of a source and saves it.
type Indexer struct {
	Source  Source
	Catalog Catalog
}

// Run indexes the named files, or all files of the source when none is named.
func (ix *Indexer) Run(ctx context.Context, names []string) (Summary, error) {
	names, err := ix.choose(ctx, names)
	if err != nil {
		return Summary{}, err
	}
	index := domain.NewIndex()
	var summary Summary
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return Summary{}, err
		}
		doc, err := ix.Source.Read(name)
		if err != nil {
			summary.Missing = append(summary.Missing, name)
			continue
		}
		if err := index.Add(doc); err != nil {
			return Summary{}, fmt.Errorf("index %s: %w", name, err)
		}
	}
	if err := ix.Catalog.Save(index); err != nil {
		return Summary{}, err
	}
	summary.Indexed = len(index.Documents)
	summary.Words = len(index.Postings)
	return summary, nil
}

// choose returns the names to read, sorted and each one once.
func (ix *Indexer) choose(ctx context.Context, names []string) ([]string, error) {
	if slices.Contains(names, "") {
		return nil, errors.New("a file name is empty")
	}
	chosen := slices.Clone(names)
	if len(chosen) == 0 {
		all, err := ix.Source.List(ctx)
		if err != nil {
			return nil, fmt.Errorf("list files: %w", err)
		}
		chosen = all
	}
	for i, name := range chosen {
		chosen[i] = path.Clean(name)
	}
	slices.Sort(chosen)
	return slices.Compact(chosen), nil
}

// Search looks a query up in the saved index.
func Search(catalog Catalog, query string) ([]domain.Hit, error) {
	index, err := catalog.Load()
	if err != nil {
		return nil, err
	}
	return index.Search(query)
}
