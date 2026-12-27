package doctor

import (
	"bytes"
	"encoding/json"
	"slices"
)

// hookFields are the fields of a hook, with the form in which Claude Code takes each. It leaves out a hook that has one in
// another form (Claude Code 2.1.358).
var hookFields = map[string]func(json.RawMessage) bool{
	"timeout": isAboveZero, "async": isTrueOrFalse, "asyncRewake": isTrueOrFalse, "once": isTrueOrFalse,
	"if": isText, "statusMessage": isText, "args": isTexts,
	"shell": func(raw json.RawMessage) bool { return string(raw) == `"bash"` || string(raw) == `"powershell"` },
}

func isCommandHook(hook map[string]json.RawMessage) bool {
	if string(hook["type"]) != `"command"` {
		return false
	}
	for name, isInForm := range hookFields {
		if value, isSet := hook[name]; isSet && !isInForm(value) {
			return false
		}
	}
	return true
}

func isText(raw json.RawMessage) bool { return bytes.HasPrefix(raw, []byte(`"`)) }

func isTexts(raw json.RawMessage) bool {
	var values []json.RawMessage
	return json.Unmarshal(raw, &values) == nil && values != nil && !slices.ContainsFunc(values, func(value json.RawMessage) bool { return !isText(value) })
}

func isTrueOrFalse(raw json.RawMessage) bool { return string(raw) == "true" || string(raw) == "false" }

func isAboveZero(raw json.RawMessage) bool {
	var number float64
	return json.Unmarshal(raw, &number) == nil && number > 0
}
