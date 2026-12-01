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
	for _, attribute := range everyQuotedAttribute([]byte{'a', 'Z', '&', ';', '1', '#', 'x', ' ', 'f', 'g'}, 4) {
		if message := checkAttributeString(attribute); message != "" && len(failures) < 10 {
			failures = append(failures, message)
		}
	}
	if len(failures) > 0 {
		t.Errorf("the workaround and the upstream grammar disagree (GitHub issue #1082); the first:\n%s", strings.Join(failures, "\n"))
	}
}

// everyQuotedAttribute is every string of up to length of the symbols, the empty one included, in either quote.
func everyQuotedAttribute(symbols []byte, length int) []string {
	var quoted []string
	for _, content := range everyString(symbols, length) {
		quoted = append(quoted, `"`+content+`"`, `'`+content+`'`)
	}
	return quoted
}

func everyString(symbols []byte, length int) []string {
	all := []string{""}
	last := []string{""}
	for range length {
		last = appendEachSymbol(last, symbols)
		all = append(all, last...)
	}
	return all
}

// appendEachSymbol is every string made of one of prefixes and one of the symbols.
func appendEachSymbol(prefixes []string, symbols []byte) []string {
	var next []string
	for _, prefix := range prefixes {
		for _, symbol := range symbols {
			next = append(next, prefix+string(symbol))
		}
	}
	return next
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
