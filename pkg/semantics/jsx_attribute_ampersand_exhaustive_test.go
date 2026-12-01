package semantics

import (
	"context"
	"strconv"
	"strings"
	"testing"
)

// For every string of up to four of the symbols that matter, in either quote, the workaround finds a rejected ampersand
// exactly when the upstream grammar reports an error, and recovers a clean tree whenever it does. The grammar and the
// predicate cannot drift apart unnoticed.
func TestTheWorkaroundFiresExactlyWhenTheUpstreamGrammarRejectsTheString(t *testing.T) {
	var failures []string
	for _, content := range everyAttributeContent([]byte{'a', 'Z', '&', ';', '1', '#', 'x', ' ', 'f', 'g'}, 4) {
		for _, quote := range []string{`"`, `'`} {
			if message := checkAttributeString(quote + content + quote); message != "" && len(failures) < 10 {
				failures = append(failures, message)
			}
		}
	}
	if len(failures) > 0 {
		t.Errorf("the workaround and the upstream grammar disagree (GitHub issue #1082); the first:\n%s", strings.Join(failures, "\n"))
	}
}

// everyAttributeContent is every string of up to length of the symbols, the empty one included.
func everyAttributeContent(symbols []byte, length int) []string {
	contents := []string{""}
	last := []string{""}
	for range length {
		var next []string
		for _, prefix := range last {
			for _, symbol := range symbols {
				next = append(next, prefix+string(symbol))
			}
		}
		contents = append(contents, next...)
		last = next
	}
	return contents
}

func checkAttributeString(attribute string) string {
	source := []byte("export const A = () => <a href=" + attribute + ">x</a>;\n")
	parser := newSyntaxParser()
	tree, err := parser.parse(context.Background(), source, LanguageTSX)
	if err != nil {
		return err.Error()
	}
	rejected := tree.RootNode().HasError()
	tree.Close()
	candidates := len(rejectedAttributeAmpersands(source)) > 0
	if rejected != candidates {
		return attribute + ": the upstream grammar rejects it = " + strconv.FormatBool(rejected) + ", the workaround finds a candidate = " + strconv.FormatBool(candidates)
	}
	if !rejected {
		return ""
	}
	recovered, _ := reparseWithoutRejectedAmpersands(context.Background(), parser, source)
	if recovered == nil {
		return attribute + ": no clean tree was recovered"
	}
	recovered.Close()
	return ""
}
