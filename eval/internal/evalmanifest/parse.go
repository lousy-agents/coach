package evalmanifest

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Parse reads a manifest and validates it. A row with a field the schema does not define is an error of its own,
// and so is a value of the wrong JSON type; every other problem comes back together in a *ValidationError. The rest of
// a fixture's manifest (its program, sources and template) is not this package's to judge and is ignored.
func Parse(data []byte) (Manifest, error) {
	var envelope struct {
		SchemaVersion string            `json:"schema_version"`
		Language      []string          `json:"language"`
		Rows          []json.RawMessage `json:"rows"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return Manifest{}, fmt.Errorf("manifest is not JSON of the expected shape: %w", err)
	}
	manifest := Manifest{SchemaVersion: envelope.SchemaVersion, Language: envelope.Language}
	for i, raw := range envelope.Rows {
		row, err := decodeRow(raw)
		if err != nil {
			return Manifest{}, fmt.Errorf("rows[%d]: %w", i, err)
		}
		manifest.Rows = append(manifest.Rows, row)
	}
	if problems := manifest.Validate(); len(problems) > 0 {
		return manifest, &ValidationError{Problems: problems}
	}
	return manifest, nil
}

func decodeRow(raw json.RawMessage) (Row, error) {
	var row Row
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	return row, decoder.Decode(&row)
}
