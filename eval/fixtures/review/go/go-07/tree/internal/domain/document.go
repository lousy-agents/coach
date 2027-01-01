// Package domain holds documents, words and the index that joins them.
package domain

import (
	"strings"
	"unicode"
)

// Document is the text of one file. Path is relative to the folder and uses
// forward slashes.
type Document struct {
	Path string
	Text string
}

// Words splits a text into lower-case words. A word is a run of letters and
// digits; an apostrophe inside a word belongs to it.
func Words(text string) []string {
	runes := []rune(strings.ToLower(text))
	var words []string
	start := -1
	for i, r := range runes {
		inside := isWordRune(r) || (start >= 0 && isApostrophe(r) && i+1 < len(runes) && isWordRune(runes[i+1]))
		switch {
		case inside && start < 0:
			start = i
		case !inside && start >= 0:
			words = append(words, normal(runes[start:i]))
			start = -1
		}
	}
	if start >= 0 {
		words = append(words, normal(runes[start:]))
	}
	return words
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r)
}

func isApostrophe(r rune) bool {
	return r == '\'' || r == '\u2019'
}

// normal writes both apostrophes the same way.
func normal(word []rune) string {
	return strings.ReplaceAll(string(word), "\u2019", "'")
}
