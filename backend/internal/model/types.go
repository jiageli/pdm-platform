package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ID is a decimal identifier. The API contract requires every id to be a
// decimal string, while MySQL stores identifiers as BIGINT. ID keeps the
// database representation numeric and the JSON representation a string.
type ID uint64

func ParseID(s string) (ID, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty id")
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid id %q", s)
	}
	return ID(v), nil
}

func (id ID) String() string { return strconv.FormatUint(uint64(id), 10) }

func (id ID) MarshalJSON() ([]byte, error) {
	return []byte(`"` + id.String() + `"`), nil
}

func (id *ID) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*id = 0
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		v, err := ParseID(s)
		if err != nil {
			return err
		}
		*id = v
		return nil
	}
	var n uint64
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*id = ID(n)
	return nil
}

func (id ID) Value() (driver.Value, error) { return int64(id), nil }

func (id *ID) Scan(v any) error {
	switch x := v.(type) {
	case nil:
		*id = 0
	case int64:
		*id = ID(x)
	case uint64:
		*id = ID(x)
	case int:
		*id = ID(x)
	case []byte:
		n, err := strconv.ParseUint(string(x), 10, 64)
		if err != nil {
			return err
		}
		*id = ID(n)
	case string:
		n, err := strconv.ParseUint(x, 10, 64)
		if err != nil {
			return err
		}
		*id = ID(n)
	default:
		return fmt.Errorf("cannot scan %T into ID", v)
	}
	return nil
}

// StringList is stored as a JSON array in a TEXT column and exposed as a JSON
// array by the API.
type StringList []string

func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]string(s))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (s *StringList) Scan(v any) error {
	var raw []byte
	switch x := v.(type) {
	case nil:
		*s = nil
		return nil
	case []byte:
		raw = x
	case string:
		raw = []byte(x)
	default:
		return fmt.Errorf("cannot scan %T into StringList", v)
	}
	if len(raw) == 0 {
		*s = nil
		return nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return err
	}
	*s = out
	return nil
}

// Strings returns a copy with nil replaced by an empty array.
func (s StringList) Strings() []string {
	if s == nil {
		return []string{}
	}
	return []string(s)
}

// Date is a calendar date stored in a DATE column and rendered as YYYY-MM-DD,
// matching openapi.yaml format: date.
type Date string

func (d Date) String() string { return string(d) }

func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(string(d)) }

func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	*d = Date(s)
	return nil
}

func (d Date) Value() (driver.Value, error) { return string(d), nil }

func (d *Date) Scan(v any) error {
	switch x := v.(type) {
	case nil:
		*d = ""
	case time.Time:
		*d = Date(x.Format("2006-01-02"))
	case []byte:
		*d = Date(normalizeDate(string(x)))
	case string:
		*d = Date(normalizeDate(x))
	default:
		return fmt.Errorf("cannot scan %T into Date", v)
	}
	return nil
}

func normalizeDate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 10 {
		if _, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return s[:10]
		}
	}
	return s
}
