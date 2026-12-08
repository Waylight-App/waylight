package main

import (
	"context"
	"time"

	"waylight/internal/modules"
	"waylight/internal/modules/calendar"
	"waylight/internal/modules/services"
	"waylight/internal/modules/todos"
	"waylight/internal/modules/waste"
	"waylight/internal/modules/weather"
	weatherdomain "waylight/internal/modules/weather/domain"
	"waylight/internal/shared/kernel"
)

// agendaCalendarDays is how many days of appointments the outlook asks for:
// today and tomorrow.
const agendaCalendarDays = 2

// useTonightAgenda lets the Tonight card of the weather module read the
// calendar, to-do, waste and services modules (#941). A module that is
// switched off, or that the caller may not read, leaves its part empty.
func useTonightAgenda(registry *modules.Registry, mayRead func(ctx context.Context, module string) bool) {
	src := tonightAgenda{mayRead: mayRead}
	var w *weather.Module
	for _, m := range registry.All() {
		switch m := m.(type) {
		case *weather.Module:
			w = m
		case *calendar.Module:
			src.calendar = m
		case *todos.Module:
			src.todos = m
		case *waste.Module:
			src.waste = m
		case *services.Module:
			src.services = m
		}
	}
	if w != nil {
		w.UseAgenda(src)
	}
}

// tonightAgenda implements the weather module's AgendaSource.
type tonightAgenda struct {
	mayRead  func(ctx context.Context, module string) bool
	calendar *calendar.Module
	todos    *todos.Module
	waste    *waste.Module
	services *services.Module
}

// allowed reports whether the caller may see a module's part. Members and
// API tokens keep their module rules. Guest and kiosk displays only reach
// the agenda while a Tonight card with the agenda switched on is on their
// tabs (guestScope), which is the owner's choice to show it there.
func (a tonightAgenda) allowed(ctx context.Context, module string) bool {
	p := kernel.PrincipalFrom(ctx)
	return p.IsGuest() || p.IsKiosk() || a.mayRead == nil || a.mayRead(ctx, module)
}

// Events implements weather's AgendaSource. Only people who can connect a
// calendar are told that none is connected, not guest or kiosk displays.
func (a tonightAgenda) Events(ctx context.Context) ([]weatherdomain.AgendaEvent, error) {
	if a.calendar == nil || !a.allowed(ctx, "calendar") {
		return nil, nil
	}
	agenda, err := a.calendar.Upcoming(ctx, agendaCalendarDays)
	if notConfigured(err) {
		if p := kernel.PrincipalFrom(ctx); p.IsGuest() || p.IsKiosk() {
			return nil, nil
		}
		return nil, weatherdomain.ErrNoCalendar
	}
	if err != nil {
		return nil, err
	}
	var out []weatherdomain.AgendaEvent
	for _, e := range agenda.Events {
		out = append(out, weatherdomain.AgendaEvent{Title: e.Summary, Start: e.Start, End: e.End, AllDay: e.AllDay})
	}
	return out, nil
}

// Todos implements weather's AgendaSource: open to-dos with a due date.
func (a tonightAgenda) Todos(ctx context.Context) ([]weatherdomain.AgendaTodo, error) {
	if a.todos == nil || !a.allowed(ctx, "todos") {
		return nil, nil
	}
	list, err := a.todos.OpenTodos(ctx)
	if err != nil {
		return nil, err
	}
	var out []weatherdomain.AgendaTodo
	for _, t := range list {
		if !t.Due.IsZero() {
			out = append(out, weatherdomain.AgendaTodo{Title: t.Title, Due: t.Due})
		}
	}
	return out, nil
}

// Collections implements weather's AgendaSource; dates are calendar days.
func (a tonightAgenda) Collections(ctx context.Context) ([]weatherdomain.AgendaCollection, error) {
	if a.waste == nil || !a.allowed(ctx, "waste") {
		return nil, nil
	}
	o, err := a.waste.Upcoming(ctx)
	if notConfigured(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]weatherdomain.AgendaCollection, 0, len(o.Types))
	for _, u := range o.Types {
		days := make([]time.Time, 0, len(u.Dates))
		for _, d := range u.Dates {
			days = append(days, time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC))
		}
		out = append(out, weatherdomain.AgendaCollection{Label: u.Style.Label, Days: days})
	}
	return out, nil
}

// ServicesDown implements weather's AgendaSource; sample and hidden tiles
// are no outage.
func (a tonightAgenda) ServicesDown(ctx context.Context) ([]string, error) {
	if a.services == nil || !a.allowed(ctx, "services") {
		return nil, nil
	}
	list, err := a.services.Services(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, s := range list {
		if s.State == "offline" && !s.Example && !s.Hidden {
			out = append(out, s.Name)
		}
	}
	return out, nil
}
