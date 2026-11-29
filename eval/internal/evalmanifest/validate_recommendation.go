package evalmanifest

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// maxFragmentLength keeps a recommendation assertion to a fragment of the advice. A sentence copied whole is what Coach
// said, not what the published definition requires.
const maxFragmentLength = 80

func (r Row) recommendationProblems(name string) []Problem {
	if r.Recommendation == nil {
		return nil
	}
	fragments := append(append([]string{}, r.Recommendation.Contains...), r.Recommendation.Excludes...)
	if len(fragments) == 0 {
		return []Problem{{Row: name, Field: "recommendation", Message: "asserts nothing: give contains or excludes at least one fragment"}}
	}
	var problems []Problem
	for _, fragment := range fragments {
		problems = append(problems, fragmentProblems(name, fragment)...)
	}
	return problems
}

func fragmentProblems(name, fragment string) []Problem {
	switch {
	case strings.TrimSpace(fragment) == "":
		return []Problem{{Row: name, Field: "recommendation", Message: "a fragment must not be empty"}}
	case utf8.RuneCountInString(fragment) > maxFragmentLength:
		return []Problem{{Row: name, Field: "recommendation", Message: fmt.Sprintf("a fragment is at most %d characters, not a whole sentence", maxFragmentLength)}}
	}
	return nil
}
