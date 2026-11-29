package main

import "strings"

// shellCommands splits one line of a shell script into its simple commands, each as its words with the quotes taken off
// and their contents kept as written (a backslash inside single quotes is a backslash). A command ends at an unquoted
// pipe, parenthesis, semicolon or ampersand. The second result is true when a quote is still open at the end of the line.
// It reads the scripts this repository ships, not every shell.
func shellCommands(line string) ([][]string, bool) {
	var (
		commands [][]string
		words    []string
		word     strings.Builder
		inWord   bool
		quote    rune
	)
	endWord := func() {
		if inWord {
			words = append(words, word.String())
			word.Reset()
			inWord = false
		}
	}
	endCommand := func() {
		endWord()
		if len(words) > 0 {
			commands = append(commands, words)
			words = nil
		}
	}
	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case strings.ContainsRune("|();&", r):
			endCommand()
		case r == ' ' || r == '\t':
			endWord()
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	endCommand()
	return commands, quote != 0
}
