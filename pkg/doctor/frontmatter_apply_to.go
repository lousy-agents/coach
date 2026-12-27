package doctor

import (
	"bytes"
	"errors"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
	"github.com/lousy-agents/coach/pkg/doctor/internal/vscodefront"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// applyToReading records the applyTo that VS Code reads, and works out whether a YAML parser would read the same.
func applyToReading(text []byte, header vscodefront.Header, entry vscodefront.Entry, found bool, tick func() bool) keyReading {
	read := keyReading{}
	value := entry.Text.Text
	if len(value) > 0 {
		read.patterns.add(string(value[:min(len(value), maxPatternBytes+1)]))
		read.patterns.count()
	}
	keys := keyFinder{text: text, start: header.Start, end: header.End, tick: tick}
	switch status := applyToStatus(text, header, entry, found, tick); status {
	case "":
	case keyNotRead:
		read.problem = keys.writtenProblem(applyToKey, status)
	default:
		read.problem = keys.problem(applyToKey, status)
	}
	return read
}

// applyToStatus says what is wrong with an applyTo, or "" when nothing is. A header that YAML parsers would not take for
// frontmatter, or that is longer than any of them is known to read, is not compared with what one reads.
func applyToStatus(text []byte, header vscodefront.Header, entry vscodefront.Entry, found bool, tick func() bool) keyStatus {
	read := entry.Text.Text
	switch {
	case entry.Kind == vscodefront.List:
		return keyIsList
	case entry.Kind == vscodefront.Mapping:
		return keyIsMapping
	case !header.IsClosed && len(read) > 0:
		return keyNotClosed
	case !header.IsClosed, header.End-header.Start > claudefront.MaxLength:
		return ""
	}
	written, hasValue, err := yamlValue(text[header.Start:header.End], tick)
	switch {
	case errors.Is(err, yamlblock.ErrTooDeep), errors.Is(err, yamlblock.ErrUnsupported), errors.Is(err, yamlblock.ErrStopped):
		return ""
	case !found && (err != nil || hasValue):
		return keyNotRead
	case len(read) == 0:
		return ""
	case err != nil:
		return notYAMLStatus(text[header.Start:header.End], entry, tick)
	case written != string([]rune(string(read))): // both read U+FFFD for each byte that is not UTF-8
		return keyReadsDiffer
	}
	return ""
}

// notYAMLStatus says of an entry in a block that is not YAML whether text after its value's quotes is a reason for that: more
// than a comment, on a line that starts with its key. It also says when the only reason is a star at the start of the value.
func notYAMLStatus(block []byte, entry vscodefront.Entry, tick func() bool) keyStatus {
	before, after := block[:entry.Key.Start], bytes.TrimLeft(lineText(block[entry.Text.End:]), " \t")
	line := before[bytes.LastIndexAny(before, "\r\n")+1:]
	if isQuote(block[entry.Text.Start]) && len(bytes.TrimSpace(line)) == 0 && len(after) > 0 && after[0] != '#' {
		return keyTextAfterQuotes
	}
	if isOnlyUnquotedStar(block, entry, tick) {
		return keyUnquotedStar
	}
	return keyNotYAML
}

// yamlValue returns the applyTo that a strict YAML parser reads from block: one that refuses a key given twice, as YAML does.
// It reports whether there is a value at all, whether or not it is a string.
func yamlValue(block []byte, tick func() bool) (text string, hasValue bool, err error) {
	keys, err := yamlblock.Parse(block, tick)
	if err == nil && keys.HasRepeatedKey() {
		err = yamlblock.ErrSyntax
	}
	if err != nil {
		return "", false, err
	}
	value, found := keys.Value(applyToKey)
	if !found || value.IsNull() {
		return "", false, nil
	}
	text, _ = value.Text()
	return text, true, nil
}
