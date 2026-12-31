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
var recordSchemaJSON []byte

//go:embed grades.schema.json
var gradesSchemaJSON []byte

var (
	recordSchema = compiled("raw_record.schema.json", recordSchemaJSON)
	gradesSchema = compiled("grades.schema.json", gradesSchemaJSON)
)

func compiled(name string, source []byte) func() (*jsonschema.Schema, error) {
	return sync.OnceValues(func() (*jsonschema.Schema, error) {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(source))
		if err != nil {
			return nil, err
		}
		compiler := jsonschema.NewCompiler()
		if err := compiler.AddResource(name, doc); err != nil {
			return nil, err
		}
		return compiler.Compile(name)
	})
}

// Encode validates a record and returns it as one line of JSON.
func Encode(record Record) ([]byte, error) {
	return encode(record, Decode)
}

// Decode reads one raw record and validates it.
func Decode(data []byte) (Record, error) {
	return decode(data, recordSchema, checkRecord)
}

func encode[T any](value T, validate func([]byte) (T, error)) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	if _, err := validate(data); err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func decode[T any](data []byte, schema func() (*jsonschema.Schema, error), check func(T) error) (T, error) {
	var none, value T
	compiledSchema, err := schema()
	if err != nil {
		return none, fmt.Errorf("compile schema: %w", err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return none, fmt.Errorf("not JSON: %w", err)
	}
	if err := compiledSchema.Validate(instance); err != nil {
		return none, fmt.Errorf("does not fit the schema: %w", err)
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return none, err
	}
	return value, check(value)
}
