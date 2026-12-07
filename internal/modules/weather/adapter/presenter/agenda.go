package presenter

import (
	"time"

	"waylight/internal/modules/weather/domain"
)

// AgendaEventDTO is a timed appointment.
type AgendaEventDTO struct {
	Title string    `json:"title"`
	Start time.Time `json:"start"`
}

// AgendaTodoDTO is an open to-do; due is a calendar day (YYYY-MM-DD).
type AgendaTodoDTO struct {
	Title string `json:"title"`
	Due   string `json:"due"`
}

// AgendaCollectionDTO is a waste type with its next collection days (YYYY-MM-DD).
type AgendaCollectionDTO struct {
	Label string   `json:"label"`
	Days  []string `json:"days"`
}

// AgendaDTO is returned by GET /api/weather/tonight/agenda (#941).
type AgendaDTO struct {
	Events       []AgendaEventDTO      `json:"events"`
	Todos        []AgendaTodoDTO       `json:"todos"`
	Collections  []AgendaCollectionDTO `json:"collections"`
	ServicesDown []string              `json:"servicesDown"`
}

// Agenda maps the outlook's agenda; empty parts are empty lists, not null.
func Agenda(a domain.Agenda) AgendaDTO {
	dto := AgendaDTO{
		Events:       make([]AgendaEventDTO, 0, len(a.Events)),
		Todos:        make([]AgendaTodoDTO, 0, len(a.Todos)),
		Collections:  make([]AgendaCollectionDTO, 0, len(a.Collections)),
		ServicesDown: append([]string{}, a.ServicesDown...),
	}
	for _, e := range a.Events {
		dto.Events = append(dto.Events, AgendaEventDTO{Title: e.Title, Start: e.Start})
	}
	for _, t := range a.Todos {
		dto.Todos = append(dto.Todos, AgendaTodoDTO{Title: t.Title, Due: t.Due.Format(time.DateOnly)})
	}
	for _, c := range a.Collections {
		days := make([]string, 0, len(c.Days))
		for _, d := range c.Days {
			days = append(days, d.Format(time.DateOnly))
		}
		dto.Collections = append(dto.Collections, AgendaCollectionDTO{Label: c.Label, Days: days})
	}
	return dto
}
