package doctor

import "encoding/json"

// settingsValue is what the run reads of one value: its strings when it is a list of nothing else, and whether it is a
// string itself.
type settingsValue struct {
	texts  []string
	isText bool
}

// value reads the next value, whatever it is.
func (r settingsReader) value() (settingsValue, error) {
	first, err := r.next()
	_, isText := first.(string)
	texts, isList := []string{}, first == json.Delim('[')
	for depth := opens(first); err == nil && depth > 0; {
		var token json.Token
		token, err = r.next()
		depth += opens(token)
		if text, isText := token.(string); isText {
			texts = append(texts, text)
		} else if depth > 0 {
			isList = false
		}
	}
	if !isList {
		texts = nil
	}
	return settingsValue{texts: texts, isText: isText}, err
}

// opens is how much deeper what follows token lies than what precedes it.
func opens(token json.Token) int {
	switch token {
	case json.Delim('['), json.Delim('{'):
		return 1
	case json.Delim(']'), json.Delim('}'):
		return -1
	}
	return 0
}
