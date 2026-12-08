package kernel

import (
	"strings"
	"time"
)

// ParseDay reads a YYYY-MM-DD day as midnight UTC; field names the input in
// the validation error.
func ParseDay(field, text string) (time.Time, error) {
	day, err := time.Parse(time.DateOnly, strings.TrimSpace(text))
	if err != nil {
		return time.Time{}, NewValidationError(field, "Enter a date like 2026-12-24.")
	}
	return day, nil
}

// ParseOptionalDay is ParseDay with the zero time for a day not entered.
func ParseOptionalDay(field, text string) (time.Time, error) {
	if strings.TrimSpace(text) == "" {
		return time.Time{}, nil
	}
	return ParseDay(field, text)
}

// DateOf is the calendar day of t in its own location, as midnight UTC like
// parsed days, so the two compare by date alone.
func DateOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
