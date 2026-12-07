package domain

import "time"

// Agenda is what the outlook of the Tonight card reads from other modules
// (#941): only the facts the card shows, so a guest display with the card
// does not need the whole calendar, to-do, waste and services APIs.
type Agenda struct {
	Events       []AgendaEvent
	Todos        []AgendaTodo
	Collections  []AgendaCollection
	ServicesDown []string
}

// AgendaEvent is a timed appointment.
type AgendaEvent struct {
	Title string
	Start time.Time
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
