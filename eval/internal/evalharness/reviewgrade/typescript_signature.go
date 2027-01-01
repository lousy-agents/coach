package reviewgrade

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// signatureChanged says whether a planted function takes other arguments than in the planted tree. A proof that calls it
// in the old way then fails inside it, which reads like an input that it refuses. Go's compiler refuses such a proof.
// A function that is no longer there is left to the proof, whose import fails. One that is not exported is left out,
// because no proof can call it.
func signatureChanged(problem evalmanifest.ReviewProblem, planted, tree string) bool {
	return slices.ContainsFunc(problem.Sites, func(site evalmanifest.Site) bool {
		path := filepath.FromSlash(site.Path)
		before, wasThere := parameterTypes(filepath.Join(planted, path), site.Symbol)
		after, isThere := parameterTypes(filepath.Join(tree, path), site.Symbol)
		return wasThere && isThere && !takesTheSame(before, after)
	})
}

// parameter is one of a function's parameters. Its name is left out, because a caller does not see it.
type parameter struct {
	kind     string
	optional bool
}

func takesTheSame(before, after []parameter) bool {
	if len(after) < len(before) || !slices.Equal(before, after[:len(before)]) {
		return false
	}
	return !slices.ContainsFunc(after[len(before):], func(added parameter) bool { return !added.optional })
}

var blanks = regexp.MustCompile(`\s+|\breadonly\b`)

func parameterTypes(file, symbol string) ([]parameter, bool) {
	source, err := os.ReadFile(file)
	if err != nil {
		return nil, false
	}
	code := withoutComments(string(source))
	name := symbol[strings.LastIndex(symbol, ".")+1:]
	shape := `\bexport\s+(?:default\s+)?(?:async\s+)?(?:function\b\s*\*?|const|let|var)\s*` + regexp.QuoteMeta(name) + `\b[^(]*\(`
	if name != symbol {
		shape = `(?m)^[ \t]*(?:(?:public|private|protected|static|async)\s+)*` + regexp.QuoteMeta(name) + `\s*\(`
	}
	at := regexp.MustCompile(shape).FindStringIndex(code)
	if at == nil {
		return nil, false
	}
	parameters := []parameter{}
	for _, written := range splitOutside(code[at[1]:], ',') {
		if strings.TrimSpace(written) == "" {
			continue
		}
		parts := splitOutside(written, '=')
		name, kind, _ := strings.Cut(parts[0], ":")
		if strings.HasPrefix(strings.TrimSpace(name), "{") || strings.HasPrefix(strings.TrimSpace(name), "[") {
			name, kind = "", strings.Join(splitOutside(parts[0], ':')[1:], ":")
		}
		parameters = append(parameters, parameter{blanks.ReplaceAllString(kind, ""), len(parts) > 1 || strings.HasSuffix(strings.TrimSpace(name), "?")})
	}
	return parameters, true
}

// splitOutside splits text at a mark that stands in no bracket, up to the bracket that closes the text. An arrow is no mark.
func splitOutside(text string, mark rune) []string {
	text = strings.ReplaceAll(text, "=>", "\x00\x00")
	parts, start, depth := []string{}, 0, 0
	take := func(end int) { parts = append(parts, strings.ReplaceAll(text[start:end], "\x00\x00", "=>")) }
	for i, char := range text {
		switch {
		case strings.ContainsRune("([{<", char):
			depth++
		case strings.ContainsRune(")]}>", char):
			if depth == 0 {
				take(i)
				return parts
			}
			depth--
		case char == mark && depth == 0:
			take(i)
			start = i + 1
		}
	}
	take(len(text))
	return parts
}
