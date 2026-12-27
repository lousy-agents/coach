package doctor

import (
	"context"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
)

// MentionedFiles runs in and returns, sorted, the files that the run takes Claude Code to load for the @ mentions in text,
// that of the command or skill at path. It leaves out a path that Claude Code fills in when the file is used.
func MentionedFiles(in Input, path string, text []byte) []string {
	var files []string
	var a analyzer
	_, _, err := a.runListening(context.Background(), in, hearing{onChecked: func(w *walker) { files = w.mentionedFiles(path, text) }})
	if err != nil {
		panic(err)
	}
	slices.Sort(files)
	return slices.Compact(files)
}

func (w *walker) mentionedFiles(path string, text []byte) []string {
	block, _ := claudefront.Find(text)
	reader := newMentionReader(w, path, text, block.Body)
	tokens, _ := findMentions(text, block.Body, len(text), func(int) bool { return true })
	files := []string{}
	for _, token := range tokens {
		name, isKnown := reader.nameOf(token)
		if target, ok := reader.find(name, token.tooLong); ok && isKnown && !token.isGlued && target.status == EdgeOK {
			files = append(files, target.real)
		}
	}
	return files
}
