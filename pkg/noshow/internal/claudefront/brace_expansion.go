package claudefront

import "strings"

// Claude Code writes out the braces of one rule's patterns to at most maxResults patterns and about maxCharacters
// characters in all. A pattern that would take more stays as it is written, braces and all, and the next is tried.
const (
	maxResults    = 1000
	maxCharacters = 262144
)

// braceExpansion writes out the braces of patterns.
type braceExpansion struct {
	tick  func() bool
	yield func(pattern string)
	// results and characters are what is left of the two limits.
	results, characters int
}

func (e *braceExpansion) write(pattern string) {
	if _, ok := firstBraces(pattern); !ok {
		e.yield(pattern)
		return
	}
	if leastResults(pattern, e.results) > e.results {
		e.yield(pattern)
		return
	}
	results, characters, ok := e.expand(pattern)
	if !ok {
		e.yield(pattern)
		return
	}
	e.results -= len(results)
	e.characters -= characters
	for _, result := range results {
		e.yield(result)
	}
}

// expand returns what pattern stands for, in order, and how many characters it took to write it out. It writes out the
// first braces of a pattern, then those of each result, and stops at the first limit it would pass: each pattern that waits
// gives one result at least.
func (e *braceExpansion) expand(pattern string) (results []string, characters int, ok bool) {
	waiting := []string{pattern}
	for len(waiting) > 0 {
		next := waiting[len(waiting)-1]
		waiting = waiting[:len(waiting)-1]
		found, hasBraces := firstBraces(next)
		if !hasBraces {
			results = append(results, next)
			continue
		}
		characters += found.size()
		if !e.tick() || characters > e.characters || len(results)+len(waiting)+len(found.choices) > e.results {
			return nil, 0, false
		}
		for i := len(found.choices) - 1; i >= 0; i-- {
			waiting = append(waiting, found.before+found.choices[i]+found.after)
		}
	}
	return results, characters, true
}

// leastResults returns a number of results that pattern has at least, without writing them out, and stops counting past
// limit. Many patterns with too many results each would otherwise cost the whole limit each.
func leastResults(pattern string, limit int) int {
	least := 1
	for least <= limit {
		found, ok := firstBraces(pattern)
		if !ok {
			break
		}
		least *= len(found.choices)
		if strings.Contains(found.written(pattern), "{}") {
			break
		}
		pattern = found.after
	}
	return least
}
