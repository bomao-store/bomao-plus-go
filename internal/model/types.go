package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// Decimal is the Go counterpart of java.math.BigDecimal. It keeps a decimal
// value and serializes as a JSON number, matching Jackson.
type Decimal = decimal.Decimal

// Timestamp reproduces Jackson's java.util.Date serialization with the
// configured pattern yyyy-MM-dd HH:mm:ss in GMT+8.
type Timestamp struct {
	time.Time
}

// DateOnly reproduces @JsonFormat(pattern = "yyyy-MM-dd").
type DateOnly struct {
	time.Time
}

// LocalDateTime reproduces Jackson's default java.time.LocalDateTime
// serialization (ISO-8601 without an offset).
type LocalDateTime struct {
	time.Time
}

var shanghai = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}()

// Location returns the application timezone used for all serialization.
func Location() *time.Location { return shanghai }

func Now() *Timestamp {
	return &Timestamp{Time: time.Now().In(shanghai)}
}

func NewTimestamp(t time.Time) *Timestamp {
	return &Timestamp{Time: t.In(shanghai)}
}

func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.In(shanghai).Format("2006-01-02 15:04:05"))
}

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		// numeric Unix milliseconds/seconds are also accepted for compatibility
		var n int64
		if err2 := json.Unmarshal(data, &n); err2 != nil {
			return err
		}
		if n > 1e12 {
			t.Time = time.UnixMilli(n).In(shanghai)
		} else {
			t.Time = time.Unix(n, 0).In(shanghai)
		}
		return nil
	}
	parsed, err := parseFlexibleTime(s)
	if err != nil {
		return err
	}
	t.Time = parsed.In(shanghai)
	return nil
}

func (t Timestamp) Value() (driver.Value, error) {
	if t.IsZero() {
		return nil, nil
	}
	return t.In(shanghai), nil
}

func (t *Timestamp) Scan(value any) error {
	return scanTime(value, &t.Time)
}

func (d DateOnly) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.In(shanghai).Format("2006-01-02"))
}

func (d *DateOnly) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := parseFlexibleTime(s)
	if err != nil {
		return err
	}
	d.Time = parsed.In(shanghai)
	return nil
}

func (d DateOnly) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, nil
	}
	return d.In(shanghai), nil
}

func (d *DateOnly) Scan(value any) error {
	return scanTime(value, &d.Time)
}

func (l LocalDateTime) MarshalJSON() ([]byte, error) {
	if l.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(l.In(shanghai).Format("2006-01-02T15:04:05"))
}

func (l *LocalDateTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := parseFlexibleTime(s)
	if err != nil {
		return err
	}
	l.Time = parsed.In(shanghai)
	return nil
}

func (l LocalDateTime) Value() (driver.Value, error) {
	if l.IsZero() {
		return nil, nil
	}
	return l.In(shanghai), nil
}

func (l *LocalDateTime) Scan(value any) error {
	return scanTime(value, &l.Time)
}

func parseFlexibleTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02",
		time.RFC3339Nano,
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, s, shanghai); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse time %q", s)
}

func scanTime(value any, dst *time.Time) error {
	if value == nil {
		*dst = time.Time{}
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		*dst = v
		return nil
	case []byte:
		return scanTime(string(v), dst)
	case string:
		parsed, err := parseFlexibleTime(v)
		if err != nil {
			return err
		}
		*dst = parsed
		return nil
	}
	return fmt.Errorf("cannot scan %T into time", value)
}

// Ptr returns a pointer to a value, useful for building nullable model fields.
func Ptr[T any](v T) *T { return &v }

// IntValue dereferences an optional integer, returning 0 when absent.
func IntValue(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// Int64Value dereferences an optional int64, returning 0 when absent.
func Int64Value(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

// StringValue dereferences an optional string, returning "" when absent.
func StringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// DecimalValue dereferences an optional decimal, returning zero when absent.
func DecimalValue(v *Decimal) Decimal {
	if v == nil {
		return decimal.Zero
	}
	return *v
}
