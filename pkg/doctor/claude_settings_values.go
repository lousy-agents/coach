package doctor

import "encoding/json"

// strings reads one value to its end, and gives errNotStrings for one that is not a list of strings.
func (r settingsReader) strings() ([]string, error) {
	first, err := r.next()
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
	if err == nil && !isList {
		return nil, errNotStrings
	}
	return texts, err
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
