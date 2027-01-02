// Package timestamp keeps the date format of the public API in one place.
package timestamp

import (
	"bytes"
	"fmt"
	"time"
)

// Layout is UTC with exactly three digits of a second, the format of Date.toISOString in JavaScript.
const Layout = "2006-01-02T15:04:05.000Z"

// Timestamp is a moment that the API sends and receives.
type Timestamp struct {
	time.Time
}

// New converts a moment to the API type.
func New(moment time.Time) Timestamp {
	return Timestamp{Time: moment}
}

// NewPtr converts an optional moment to the API type.
func NewPtr(moment *time.Time) *Timestamp {
	if moment == nil {
		return nil
	}

	return new(New(*moment))
}

// String returns the moment in the API format.
func (t Timestamp) String() string {
	return t.UTC().Format(Layout)
}

// MarshalJSON implements json.Marshaler.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	return []byte(`"` + t.String() + `"`), nil
}

// UnmarshalJSON implements json.Unmarshaler. It accepts an RFC 3339 moment and a bare date.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	raw := string(bytes.Trim(data, `"`))

	for _, layout := range []string{time.RFC3339Nano, time.DateOnly} {
		if moment, err := time.Parse(layout, raw); err == nil {
			t.Time = moment

			return nil
		}
	}

	return fmt.Errorf("parse timestamp %q: unknown format", raw)
}
