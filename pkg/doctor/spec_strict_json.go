package doctor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// decodeStrict decodes one JSON value into v as decodeStrictValue does. Errors start with name.
func decodeStrict(name string, body []byte, v any) error {
	if err := decodeStrictValue(body, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// decodeStrictValue refuses what encoding/json would otherwise accept quietly: a field v does not have, a key given
// twice, a key in another case than its field's snake_case name, and data after the value.
func decodeStrictValue(body []byte, v any) error {
	if err := checkObjectKeys(body); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("data after the top-level JSON value")
	}
	return nil
}
