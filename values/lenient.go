// Package values holds the structured values Koel stores and exchanges.
package values

import (
	"database/sql/driver"
	"encoding/json/v2"
	"fmt"
)

// Lenient is a JSON text column read as T, or as T's zero value when the stored JSON doesn't fit T, as PHP Koel's
// casts read what they can.
type Lenient[T any] struct {
	V T
}

func (lenient *Lenient[T]) Scan(src any) error {
	var text []byte
	switch value := src.(type) {
	case nil:
		lenient.V = *new(T)

		return nil
	case string:
		text = []byte(value)
	case []byte:
		text = value
	default:
		return fmt.Errorf("values: a JSON column holds text, not %T", src)
	}

	var decoded T
	if err := json.Unmarshal(text, &decoded); err != nil {
		decoded = *new(T)
	}
	lenient.V = decoded

	return nil
}

func (lenient Lenient[T]) Value() (driver.Value, error) {
	encoded, err := json.Marshal(lenient.V)
	if err != nil {
		return nil, err
	}

	return string(encoded), nil
}

func (lenient Lenient[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(lenient.V)
}

func (lenient *Lenient[T]) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &lenient.V)
}
