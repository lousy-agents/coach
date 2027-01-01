package studyreport

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"strings"
)

// writeRounded prints JSON with ten significant digits in every fraction. Processors differ in the last few digits, and
// a reader who works the numbers out again should get the same bytes.
func writeRounded(out io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var generic any
	if err := decoder.Decode(&generic); err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(rounded(generic))
}

func rounded(value any) any {
	switch each := value.(type) {
	case map[string]any:
		for key := range each {
			each[key] = rounded(each[key])
		}
	case []any:
		for i := range each {
			each[i] = rounded(each[i])
		}
	case json.Number:
		if number, err := each.Float64(); err == nil && strings.ContainsAny(each.String(), ".e") {
			return json.Number(strconv.FormatFloat(number, 'g', 10, 64))
		}
	}
	return value
}
