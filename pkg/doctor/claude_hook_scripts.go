package doctor

import (
	"path"
	"slices"
	"strings"
)

const claudeFolder = ".claude/"

// hookScripts are the paths below .claude that the hooks in the repository's own .claude/settings.json use. The settings are
// read for them only when a link below .claude makes the run ask.
type hookScripts struct {
	settings []byte
	paths    []string
}

// noteSettings keeps the text of the settings file.
func (h *hookScripts) noteSettings(content []byte) { h.settings = content }

// use reports whether a hook uses what is at path, or below it.
func (h *hookScripts) use(path string, tick func() bool) bool {
	if h.settings != nil {
		for _, words := range hookCommands(withoutBOM(h.settings), tick) {
			h.paths = append(h.paths, scriptsIn(words, tick)...)
		}
		slices.Sort(h.paths)
		h.settings = nil
	}
	_, isUsed := slices.BinarySearch(h.paths, path)
	at, _ := slices.BinarySearch(h.paths, path+"/")
	return isUsed || at < len(h.paths) && isBelow(h.paths[at], path)
}

// scriptsIn returns the paths below .claude, from the repository's root, that words name.
func scriptsIn(words []string, tick func() bool) []string {
	scripts := []string{}
	for _, word := range words {
		scripts = append(scripts, scriptsInWord(word, tick)...)
	}
	return scripts
}

// scriptsInWord returns those in one word. A word is one path when it starts with it, and otherwise a command of its own. The
// search goes on behind each path, so that a word of many takes no more than its length.
func scriptsInWord(word string, tick func() bool) []string {
	scripts := []string{}
	if first := strings.Index(word, claudeFolder); first >= 0 && startsAtRoot(word[:first]) {
		scripts = append(scripts, path.Clean(word[first:]))
	}
	for start := 0; tick(); {
		at := strings.Index(word[start:], claudeFolder)
		if at < 0 {
			break
		}
		at += start
		start = at + len(claudeFolder)
		if startsAtRoot(word[:at]) {
			script := cutAtShellMark(word[at:])
			scripts, start = append(scripts, path.Clean(script)), at+len(script)
		}
	}
	return scripts
}

const shellMarks = " \t\r\n;|&<>()`'\""

func cutAtShellMark(text string) string {
	if at := strings.IndexAny(text, shellMarks); at >= 0 {
		return text[:at]
	}
	return text
}
