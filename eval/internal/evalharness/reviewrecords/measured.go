package reviewrecords

import (
	"encoding/json"
	"errors"
)

type measurable interface {
	int64 | bool | []Finding
}

// Measured is a measurement that is either known or unknown with a reason. Its zero value is neither and does not
// encode, so a measurement nobody set cannot be read as zero.
type Measured[T measurable] struct {
	value  T
	known  bool
	reason string
}

// Known is a measurement that was taken.
func Known[T measurable](value T) Measured[T] {
	return Measured[T]{value: value, known: true}
}

// Unknown is a measurement that could not be taken, with the reason in snake_case, such as "killed".
func Unknown[T measurable](reason string) Measured[T] {
	return Measured[T]{reason: reason}
}

// Value returns the measurement, and false when it is unknown.
func (m Measured[T]) Value() (T, bool) {
	return m.value, m.known
}

// Reason says why the measurement is unknown. It is empty for a known one.
func (m Measured[T]) Reason() string {
	return m.reason
}

type unknownJSON struct {
	Unknown string `json:"unknown"`
}

func (m Measured[T]) MarshalJSON() ([]byte, error) {
	switch {
	case m.known:
		return json.Marshal(m.value)
	case m.reason != "":
		return json.Marshal(unknownJSON{Unknown: m.reason})
	}
	return nil, errors.New("a measurement is not set: record it as known or unknown")
}

func (m *Measured[T]) UnmarshalJSON(data []byte) error {
	if data[0] == '{' {
		var unknown unknownJSON
		err := json.Unmarshal(data, &unknown)
		*m = Unknown[T](unknown.Unknown)
		return err
	}
	var value T
	err := json.Unmarshal(data, &value)
	*m = Known(value)
	return err
}
