package domain

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

var (
	ErrNoPath  = errors.New("document has no path")
	ErrNoWords = errors.New("nothing to search for")
)

// Index says in which documents a word is found.
type Index struct {
	// Documents holds the paths in the order in which they were added.
	Documents []string `json:"documents"`
	// Postings holds, for each word, the paths of the documents that have it.
	Postings map[string][]string `json:"postings"`
}

func NewIndex() *Index {
	return &Index{Postings: make(map[string][]string)}
}

// Add puts a document in the index.
func (x *Index) Add(doc Document) error {
	if doc.Path == "" {
		return ErrNoPath
	}
	if slices.Contains(x.Documents, doc.Path) {
		return fmt.Errorf("document %s is already in the index", doc.Path)
	}
	x.Documents = append(x.Documents, doc.Path)
	words := Words(doc.Text)
	slices.Sort(words)
	for _, word := range slices.Compact(words) {
		x.Postings[word] = append(x.Postings[word], doc.Path)
	}
	return nil
}

// Hit is a document that a search found.
type Hit struct {
	Path string
}

// Search returns the documents that hold every word of the query, by path.
func (x *Index) Search(query string) ([]Hit, error) {
	words := Words(query)
	if len(words) == 0 {
		return nil, ErrNoWords
	}
	var hits []Hit
	for _, path := range x.Postings[words[0]] {
		missing := func(word string) bool { return !slices.Contains(x.Postings[word], path) }
		if !slices.ContainsFunc(words[1:], missing) {
			hits = append(hits, Hit{Path: path})
		}
	}
	slices.SortFunc(hits, func(a, b Hit) int { return cmp.Compare(a.Path, b.Path) })
	return hits, nil
}
