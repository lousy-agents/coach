package evalmanifest

import (
	"fmt"
	"strings"
)

// languages are the languages Coach has an analyzer for.
var languages = []string{"go", "typescript", "tsx"}

func (m Manifest) languageProblems() []Problem {
	if len(m.Language) == 0 {
		return []Problem{{Field: "language", Message: "lists no language"}}
	}
	var problems []Problem
	for _, language := range m.Language {
		if !contains(languages, language) {
			problems = append(problems, Problem{Field: "language", Message: fmt.Sprintf("%q is not one of %s", language, strings.Join(languages, ", "))})
		}
	}
	return problems
}

// languageProblems judges a row's own language against its manifest's: it may be left out only when the manifest lists
// one language, and when given it is one of them.
func (r Row) languageProblems(name string, manifestLanguages []string) []Problem {
	if r.Language == "" {
		return r.missingLanguageProblems(name, manifestLanguages)
	}
	if !contains(languages, r.Language) || !contains(manifestLanguages, r.Language) {
		return []Problem{{Row: name, Field: "language", Message: fmt.Sprintf("%q is not one of this manifest's languages (%s)", r.Language, strings.Join(manifestLanguages, ", "))}}
	}
	return nil
}

func (r Row) missingLanguageProblems(name string, manifestLanguages []string) []Problem {
	if len(manifestLanguages) > 1 {
		return []Problem{{Row: name, Field: "language", Message: "a manifest with several languages names the language of each row"}}
	}
	return nil
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
