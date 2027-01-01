package noshow

import "encoding/json"

// members returns the values of the object that raw is, by their names as written, or none when it is another value.
func members(raw json.RawMessage, tick func() bool) map[string]json.RawMessage {
	return partsOf[map[string]json.RawMessage](raw, tick)
}

// elements returns the values of the list that raw is, or none when it is another value.
func elements(raw json.RawMessage, tick func() bool) []json.RawMessage {
	return partsOf[[]json.RawMessage](raw, tick)
}

// partsOf counts a step for each 256 bytes that it reads, so that the run ends soon after a deadline.
func partsOf[T any](raw json.RawMessage, tick func() bool) T {
	var parts, none T
	for range 1 + len(raw)/256 {
		if !tick() {
			return none
		}
	}
	if json.Unmarshal(raw, &parts) != nil {
		return none
	}
	return parts
}
