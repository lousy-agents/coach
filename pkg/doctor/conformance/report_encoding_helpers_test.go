package conformance

import (
	"bytes"
	"encoding/json"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// encodeReport writes a report the one way expected.json is written: encoding/json field order, two-space indent,
// no HTML escaping (so repository text such as <, > and & reads as written), and a final newline.
func encodeReport(report doctor.Report) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(report)
	return buf.Bytes(), err
}
