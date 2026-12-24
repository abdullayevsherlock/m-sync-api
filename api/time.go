package api

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// Time is a time as the contracts want it: UTC with milliseconds, 2026-12-22T14:05:00.123Z.
type Time struct{ time.Time }

func Now() Time {
	return Time{time.Now().Truncate(time.Millisecond)}
}

func (t Time) MarshalJSON() ([]byte, error) {
	return []byte(t.UTC().Format(`"2006-01-02T15:04:05.000Z"`)), nil
}

// The rest is for GORM.

func (Time) GormDataType() string { return "timestamptz" }

func (t Time) Value() (driver.Value, error) { return t.Time, nil }

func (t *Time) Scan(value any) error {
	var ok bool
	if t.Time, ok = value.(time.Time); !ok {
		return fmt.Errorf("not a time: %v", value)
	}
	return nil
}
