package config

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

const day = 24 * time.Hour

var durationPattern = regexp.MustCompile(`^(\d+)\s*(ms|s|m|h|d|days?)?$`)

// Duration is a time span like 15m or 30d. A bare number means seconds.
type Duration time.Duration

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *Duration) UnmarshalYAML(node *yaml.Node) error {
	value, err := ParseDuration(node.Value)
	if err != nil {
		return err
	}

	*d = Duration(value)

	return nil
}

// Std returns the value for the standard library.
func (d Duration) Std() time.Duration {
	return time.Duration(d)
}

// ParseDuration understands the forms that the environment files use: 15m, 30d, 3 days, 900.
func ParseDuration(text string) (time.Duration, error) {
	match := durationPattern.FindStringSubmatch(text)
	if match == nil {
		return 0, fmt.Errorf("parse duration %q: want a number and one of ms, s, m, h, d", text)
	}

	count, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, fmt.Errorf("parse duration %q: %w", text, err)
	}

	units := map[string]time.Duration{
		"":     time.Second,
		"ms":   time.Millisecond,
		"s":    time.Second,
		"m":    time.Minute,
		"h":    time.Hour,
		"d":    day,
		"day":  day,
		"days": day,
	}

	return time.Duration(count) * units[match[2]], nil
}
