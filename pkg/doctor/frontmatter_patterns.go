package doctor

import (
	"slices"
	"strings"
)

// Bounds on what one file's patterns copy into a report, since its strings are repository data (DR-15, AC-2.7).
const (
	maxPatternBytes = 1024
	maxPatterns     = 100
)

// patternList holds a file's patterns as the report copies them: the first maxPatterns, each cut, and how many came after
// them.
type patternList struct {
	values  []RepositoryText
	leftOut int
	// bytes is what the values take in the report, counted once for the file (review round 2, R2-H1).
	bytes int64
}

func (l *patternList) add(pattern string) {
	if len(l.values) == maxPatterns {
		l.leftOut++
		return
	}
	l.values = append(l.values, copyPattern(pattern))
}

func (l *patternList) count() { l.bytes = patternBytes(l.values, l.leftOut, false) }

// copyPattern converts pattern for the report and cuts it to maxPatternBytes, reading no more than one byte past that
// (review round 1, H1). Conversion never shortens text, so that byte decides whether the copy was cut.
func copyPattern(pattern string) RepositoryText {
	prefix := pattern[:min(len(pattern), maxPatternBytes+1)]
	text, cut := cutText(repositoryText([]byte(prefix)), maxPatternBytes)
	return RepositoryText{Text: strings.Clone(text), Truncated: cut}
}

// patternFacts gathers one list of the report's facts, in path order.
type patternFacts struct {
	list []PathPatterns
	// limit is how many bytes the list may take, by the field name of that limit, used is how many it takes so far, and
	// cut is set once an entry was left out.
	limitName   string
	limit, used int64
	cut         bool
}

// record adds path's entry, unless it would take the list past its limit: then it, and every entry after it, is left out,
// with one limit-reached notice where the first was (consensus panel round 11, Q22). Entries are charged in path order, so
// the cut never depends on the order the FS lists names in, and nothing is copied for an entry left out, so a fan of links
// to one file costs little past the cut (review round 2, R2-H1). A file with no patterns gets no entry.
func (f *patternFacts) record(w *walker, path string, patterns patternList) {
	if len(patterns.values) == 0 {
		return
	}
	if !f.cut {
		size := patternsPathBytes(path) + patterns.bytes
		if size <= f.limit-f.used {
			f.used += size
			f.list = append(f.list, PathPatterns{Path: path, Values: slices.Clone(patterns.values), ValuesLeftOut: patterns.leftOut})
			return
		}
		f.cut = true
		w.notice(NoticeLimitReached, path, NoticeDetail{Limit: f.limitName, Value: f.limit})
	}
	f.list = append(f.list, PathPatterns{Path: path, Values: []RepositoryText{}, LeftOut: true})
}

// facts returns the list, empty rather than nil.
func (f *patternFacts) facts() []PathPatterns {
	if f.list == nil {
		return []PathPatterns{}
	}
	return f.list
}
