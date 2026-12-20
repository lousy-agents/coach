package doctor

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
)

// checkObjectKeys walks a JSON document and refuses a key given twice in one object, which encoding/json resolves
// by keeping the last, and any key outside lower-case ASCII snake_case, which it may fold onto a field: it matches
// case-insensitively under Unicode folding, so "ſeverity" (U+017F) would set severity. Every spec key is snake_case
// (D-4).
func checkObjectKeys(body []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	return walkJSONValue(decoder)
}

func walkJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	switch token {
	case json.Delim('{'):
		return walkJSONMembers(decoder, true)
	case json.Delim('['):
		return walkJSONMembers(decoder, false)
	}
	return nil
}

// walkJSONMembers walks the members of an object (keyed) or an array, then reads its closing delimiter.
func walkJSONMembers(decoder *json.Decoder, keyed bool) error {
	var keys []string
	for decoder.More() {
		key, err := readMemberKey(decoder, keyed, keys)
		if err != nil {
			return err
		}
		keys = append(keys, key)
		if err := walkJSONValue(decoder); err != nil {
			return err
		}
	}
	_, err := decoder.Token()
	return err
}

// readMemberKey reads an object member's key and checks it against the keys before it; an array member has none.
func readMemberKey(decoder *json.Decoder, keyed bool, earlier []string) (string, error) {
	if !keyed {
		return "", nil
	}
	token, err := decoder.Token()
	if err != nil {
		return "", err
	}
	key, _ := token.(string)
	return key, firstUnmet(
		require(!slices.Contains(earlier, key), "duplicate key %q", key),
		require(isSnakeCaseKey(key), "key %q is not lower-case ASCII snake_case", key),
	)
}

// isSnakeCaseKey accepts a non-empty key of ASCII lower-case letters, digits and underscores.
func isSnakeCaseKey(key string) bool {
	return key != "" && strings.Trim(key, "abcdefghijklmnopqrstuvwxyz0123456789_") == ""
}
