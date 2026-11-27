package sungrow

import (
	"encoding/json"
	"strings"
)

// PointID accepts the numeric and string forms of a measuring point ID.
type PointID string

func (id *PointID) UnmarshalJSON(data []byte) error {
	text, err := numberOrString(data)
	if err != nil {
		return err
	}
	*id = PointID(text)
	return nil
}

// Number preserves numeric values and text markers such as "--".
type Number string

func (n *Number) UnmarshalJSON(data []byte) error {
	text, err := numberOrString(data)
	if err != nil {
		return err
	}
	*n = Number(text)
	return nil
}

func (n Number) MarshalJSON() ([]byte, error) {
	if data, err := json.Marshal(json.Number(n)); err == nil {
		return data, nil
	}
	return json.Marshal(string(n))
}

// Float64 parses the value as a floating-point number.
func (n Number) Float64() (float64, error) {
	return json.Number(n).Float64()
}

// Int64 parses the value as an integer.
func (n Number) Int64() (int64, error) {
	return json.Number(n).Int64()
}

func numberOrString(data []byte) (string, error) {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		return text, nil
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return "", err
	}
	return number.String(), nil
}

// Bool handles flags that iSolarCloud sends as booleans, integers, or strings.
type Bool bool

func (b *Bool) UnmarshalJSON(data []byte) error {
	var number int64
	if err := json.Unmarshal(data, &number); err == nil {
		*b = number != 0
		return nil
	}
	var value bool
	if err := json.Unmarshal(data, &value); err == nil {
		*b = Bool(value)
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	switch strings.ToLower(text) {
	case "1", "true", "yes", "on":
		*b = true
	default:
		*b = false
	}
	return nil
}

// UnitValue is a measurement whose value may be a JSON number or string.
type UnitValue struct {
	Unit  string `json:"unit"`
	Value Number `json:"value"`
}
