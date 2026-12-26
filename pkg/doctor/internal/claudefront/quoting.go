package claudefront

import (
	"bytes"
	"errors"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

type quoting int

const (
	leaveAsIs quoting = iota
	putQuotes
	giveUp
)

// howToQuote decides what Claude Code does with value, on a line that ends in CR LF when hasCR is set.
func howToQuote(value []byte, hasCR bool, tick func() bool) quoting {
	if len(value) == 0 || isInQuotes(value) || !mayNeedQuotes(value) {
		return leaveAsIs
	}
	if opensAlone := bytes.IndexByte([]byte("\"'["), value[0]) >= 0; !opensAlone && !hasCR {
		return putQuotes
	}
	alone, err := readAlone(value, tick)
	valid := err == nil
	switch {
	case errors.Is(err, yamlblock.ErrTooDeep): // left as it is, it keeps the whole block from being read
		return leaveAsIs
	case valid && (value[0] == '"' || value[0] == '\''), alone.isList && value[0] == '[':
		if hasCR && alone.hasAlias {
			return giveUp
		}
		return leaveAsIs
	case hasCR && (valid && !alone.isAsWritten || !valid && quotesChangeIt(value)):
		return giveUp
	}
	return putQuotes
}

func isInQuotes(value []byte) bool {
	first, last := value[0], value[len(value)-1]
	return first == last && (first == '"' || first == '\'')
}

func mayNeedQuotes(value []byte) bool {
	return bytes.ContainsAny(value, "{}[]*&#!|>%@`") || bytes.Contains(value, []byte(": "))
}

// aloneValue is what a value is as YAML when nothing else stands around it. isAsWritten marks text that says what quotes
// around it would.
type aloneValue struct{ isList, hasAlias, isAsWritten bool }

func readAlone(value []byte, tick func() bool) (aloneValue, error) {
	const key = "x"
	keys, err := yamlblock.Parse(append(append([]byte(key+": "), value...), '\n'), tick)
	if err != nil {
		return aloneValue{}, err
	}
	read, _ := keys.Value(key)
	text, isText := read.Text()
	return aloneValue{isList: read.IsList(), hasAlias: keys.Aliases > 0, isAsWritten: isText && text == string(jstext.Trim(value))}, nil
}

// quotesChangeIt reports a value that is not valid YAML alone and that quotes would make say something else.
func quotesChangeIt(value []byte) bool {
	switch value[0] {
	case '"', '\'', '|', '>', '!', '&':
		return true
	case '[':
		return !bytes.HasSuffix(jstext.Trim(value), []byte("]")) || hasComment(value)
	case '{':
		return bytes.IndexByte(value, '}') < 0 || hasComment(value)
	case '*':
		return isAlias(value) || hasComment(value)
	}
	return hasComment(value)
}

// hasComment reports a # after white space.
func hasComment(value []byte) bool {
	for i := 1; i < len(value); i++ {
		if value[i] == '#' && endsInSpace(value[:i]) {
			return true
		}
	}
	return false
}

func endsInSpace(text []byte) bool {
	last, _ := utf8.DecodeLastRune(text)
	return jstext.IsSpace(last)
}

// isAlias reports a value that starts with an alias and then ends, or goes on with white space or a comma.
func isAlias(value []byte) bool {
	end := 1
	for end < len(value) && (isKeyByte(value[end]) || '0' <= value[end] && value[end] <= '9') {
		end++
	}
	return end > 1 && (end == len(value) || value[end] == ',' || jstext.SpaceEnd(value, end) > end)
}
