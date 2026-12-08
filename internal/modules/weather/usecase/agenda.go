package usecase

import (
	"context"
	"errors"
	"time"

	"waylight/internal/modules/weather/domain"
	"waylight/internal/shared/kernel"
)

// AgendaHorizon bounds the agenda to what the card can show: tonight,
// tomorrow and the night in between, in any time zone.
const AgendaHorizon = 72 * time.Hour

const day = 24 * time.Hour

// AgendaSource reads the modules the outlook draws on; the composition root
// adapts them. Each method returns nothing when its module is switched off.
type AgendaSource interface {
	// Events lists the appointments of today and the next days that have not
	// ended; domain.ErrNoCalendar when the caller has none to connect to.
	Events(ctx context.Context) ([]domain.AgendaEvent, error)
	// Todos lists the open to-dos with a due date.
	Todos(ctx context.Context) ([]domain.AgendaTodo, error)
	// Collections lists the waste types with their next collection days.
	Collections(ctx context.Context) ([]domain.AgendaCollection, error)
	// ServicesDown lists the names of the services that are down now.
	ServicesDown(ctx context.Context) ([]string, error)
}

// Agenda is the input port of the outlook's agenda (#941).
type Agenda interface {
	// Agenda returns the facts of the next AgendaHorizon. A failing source
	// leaves its part empty and the others intact, like the card did when it
	// asked each module itself.
	Agenda(ctx context.Context) domain.Agenda
}

type agenda struct {
	source func() AgendaSource
	clock  kernel.Clock
}

// NewAgenda returns the Agenda use case. source is read on every call
// because the composition root sets it after all modules exist; nil means
// no agenda.
func NewAgenda(source func() AgendaSource, clock kernel.Clock) Agenda {
	return &agenda{source: source, clock: clock}
}

// Agenda implements Agenda.
func (uc *agenda) Agenda(ctx context.Context) domain.Agenda {
	src := uc.source()
	if src == nil {
		return domain.Agenda{}
	}
	now := uc.clock.Now()
	until := now.Add(AgendaHorizon)
	var a domain.Agenda
	events, err := src.Events(ctx)
	a.CalendarMissing = errors.Is(err, domain.ErrNoCalendar)
	if err == nil {
		for _, e := range events {
			// All-day dates have no zone, so the source decides when they ended.
			if (e.AllDay || e.End.After(now)) && e.Start.Before(until) {
				a.Events = append(a.Events, e)
			}
		}
	}
	if todos, err := src.Todos(ctx); err == nil {
		// Due dates are calendar days; one day back keeps today's in any zone.
		from := now.Add(-day)
		for _, t := range todos {
			if !t.Due.Before(from) && t.Due.Before(until) {
				a.Todos = append(a.Todos, t)
			}
		}
	}
	if collections, err := src.Collections(ctx); err == nil {
		for _, c := range collections {
			var days []time.Time
			for _, d := range c.Days {
				if d.Before(until) {
					days = append(days, d)
				}
			}
			if len(days) > 0 {
				a.Collections = append(a.Collections, domain.AgendaCollection{Label: c.Label, Days: days})
			}
		}
	}
	if down, err := src.ServicesDown(ctx); err == nil {
		a.ServicesDown = down
	}
	return a
}
