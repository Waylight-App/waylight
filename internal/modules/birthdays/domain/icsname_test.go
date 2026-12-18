package domain

import "testing"

func TestBirthdayName(t *testing.T) {
	for in, want := range map[string]string{
		"Anna Müller":             "Anna Müller",
		"🎂 Anna Müller":           "Anna Müller",
		"Anna Müller's birthday":  "Anna Müller",
		"Anna’s Birthday":         "Anna",
		"Hans' Geburtstag":        "Hans",
		"Geburtstag von Anna":     "Anna",
		"Birthday of Anna Müller": "Anna Müller",
		"Geburtstag: Anna":        "Anna",
		"Anna Geburtstag":         "Anna",
		"Anna (1990)":             "Anna",
		"🎂 Jonas Meyer (1988)":    "Jonas Meyer",
		"  ":                      "",
		"Birthday":                "Birthday",
	} {
		if got := BirthdayName(in); got != want {
			t.Errorf("BirthdayName(%q) = %q, want %q", in, got, want)
		}
	}
}
