package domain

import (
	"errors"
	"time"
)

// ErrNoCalendar reports that the caller has no calendar connected.
var ErrNoCalendar = errors.New("no calendar connected")

// Agenda is what the outlook of the Tonight card reads from other modules
// (#941): only the facts the card shows, so a guest display with the card
// does not need the whole calendar, to-do, waste and services APIs.
type Agenda struct {
	// CalendarMissing asks the card to offer connecting a calendar.
	CalendarMissing bool
	Events          []AgendaEvent
	Todos           []AgendaTodo
	Collections     []AgendaCollection
	ServicesDown    []string
}

// AgendaEvent is an appointment. All-day events carry calendar days, with
// the end exclusive.
type AgendaEvent struct {
	Title  string
	Start  time.Time
	End    time.Time
	AllDay bool
}

// AgendaTodo is an open to-do; Due is a calendar day.
type AgendaTodo struct {
	Title string
	Due   time.Time
}

// AgendaCollection is a waste type with its next collection days.
type AgendaCollection struct {
	Label string
	Days  []time.Time
}
