package reviewrecords

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed raw_record.schema.json
var schemaJSON []byte

const schemaName = "raw_record.schema.json"

var compiledSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		return nil, err
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemaName, doc); err != nil {
		return nil, err
	}
	return compiler.Compile(schemaName)
})

// Encode validates a record and returns it as one line of JSON.
func Encode(record Record) ([]byte, error) {
	data, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("encode raw record: %w", err)
	}
	if _, err := Decode(data); err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Decode reads one raw record and validates it.
func Decode(data []byte) (Record, error) {
	schema, err := compiledSchema()
	if err != nil {
		return Record{}, fmt.Errorf("compile raw record schema: %w", err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return Record{}, fmt.Errorf("raw record is not JSON: %w", err)
	}
	if err := schema.Validate(instance); err != nil {
		return Record{}, fmt.Errorf("raw record does not fit its schema: %w", err)
	}
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, fmt.Errorf("raw record: %w", err)
	}
	if err := checkRecord(record); err != nil {
		return Record{}, fmt.Errorf("raw record: %w", err)
	}
	return record, nil
}
