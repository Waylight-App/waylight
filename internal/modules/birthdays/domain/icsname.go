package domain

import (
	"regexp"
	"strings"
	"unicode"
)

// Calendar birthday summaries wrap the name in wording: "Anna's birthday",
// "Geburtstag von Anna", "Anna (1990)", often behind a cake emoji.
var (
	nameLeading  = regexp.MustCompile(`(?i)^(?:birthday|geburtstag)(?:\s+(?:of|von))?\s*[:\-–]?\s+(.+)$`)
	nameTrailing = regexp.MustCompile(`(?i)^(.+?)(?:['’]s?)?\s+(?:birthday|geburtstag)$`)
	nameYear     = regexp.MustCompile(`\s*\(\d{4}\)$`)
)

// BirthdayName extracts the person's name from the summary of a birthday
// calendar event. A summary without birthday wording is returned as it is,
// without leading symbols and a trailing "(year)".
func BirthdayName(summary string) string {
	s := strings.TrimLeftFunc(strings.TrimSpace(summary), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	s = nameYear.ReplaceAllString(s, "")
	if m := nameLeading.FindStringSubmatch(s); m != nil {
		return strings.TrimSpace(m[1])
	}
	if m := nameTrailing.FindStringSubmatch(s); m != nil {
		return strings.TrimSpace(m[1])
	}
	return s
}
