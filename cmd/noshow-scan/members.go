package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// checkMembers refuses a member that shape has no field for, or one given twice. encoding/json alone takes a name in
// any case and keeps the last of two, so a caller's mistake would pass for a request it did not write.
func checkMembers(object []byte, prefix string, shape reflect.Type) *failure {
	known := memberNames(shape)
	decoder := json.NewDecoder(bytes.NewReader(object))
	if opening, err := decoder.Token(); err != nil || opening != json.Delim('{') {
		return refused(strings.TrimSuffix(prefix, ".") + " is not a JSON object")
	}
	var seen []string
	for decoder.More() {
		token, err := decoder.Token()
		name, isName := token.(string)
		var value json.RawMessage
		switch {
		case err != nil || !isName || decoder.Decode(&value) != nil:
			return refused("stdin is not one JSON object")
		case !slices.Contains(known, name):
			return refused("unknown field " + strconv.Quote(prefix+name))
		case slices.Contains(seen, name):
			return refused("the field " + strconv.Quote(prefix+name) + " is given twice")
		case string(value) == "null":
			return refused("the field " + strconv.Quote(prefix+name) + " is null")
		}
		seen = append(seen, name)
	}
	return nil
}

func memberNames(shape reflect.Type) []string {
	names := make([]string, shape.NumField())
	for i := range names {
		names[i], _, _ = strings.Cut(shape.Field(i).Tag.Get("json"), ",")
	}
	return names
}
