package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"waylight/internal/modules/weather/domain"
)

type fakeAgendaSource struct {
	events      []domain.AgendaEvent
	todos       []domain.AgendaTodo
	collections []domain.AgendaCollection
	down        []string
	eventsErr   error
}

func (f fakeAgendaSource) Events(context.Context) ([]domain.AgendaEvent, error) {
	return f.events, f.eventsErr
}
func (f fakeAgendaSource) Todos(context.Context) ([]domain.AgendaTodo, error) { return f.todos, nil }
func (f fakeAgendaSource) Collections(context.Context) ([]domain.AgendaCollection, error) {
	return f.collections, nil
}
func (f fakeAgendaSource) ServicesDown(context.Context) ([]string, error) { return f.down, nil }

func TestAgendaKeepsOnlyTheNextDays(t *testing.T) {
	now := time.Date(2026, 12, 2, 19, 0, 0, 0, time.UTC)
	date := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	src := fakeAgendaSource{
		events: []domain.AgendaEvent{
			{Title: "past", Start: now.Add(-time.Hour), End: now},
			{Title: "running", Start: now.Add(-time.Hour), End: now.Add(time.Hour)},
			{Title: "holiday", Start: date(2), End: date(3), AllDay: true},
			{Title: "dentist", Start: now.Add(13 * time.Hour), End: now.Add(14 * time.Hour)},
			{Title: "next week", Start: now.Add(7 * 24 * time.Hour), End: now.Add(8 * 24 * time.Hour)},
		},
		todos: []domain.AgendaTodo{{Title: "old", Due: date(1)}, {Title: "taxes", Due: date(3)}, {Title: "later", Due: date(20)}},
		collections: []domain.AgendaCollection{
			{Label: "Paper", Days: []time.Time{date(3), date(17)}},
			{Label: "Glass", Days: []time.Time{date(30)}},
		},
		down: []string{"NAS"},
	}
	a := NewAgenda(func() AgendaSource { return src }, &stepClock{now: now}).Agenda(context.Background())
	if len(a.Events) != 3 || a.Events[0].Title != "running" || a.Events[2].Title != "dentist" || a.CalendarMissing {
		t.Fatalf("events = %+v", a.Events)
	}
	if len(a.Todos) != 1 || a.Todos[0].Title != "taxes" {
		t.Fatalf("todos = %+v", a.Todos)
	}
	if len(a.Collections) != 1 || len(a.Collections[0].Days) != 1 || a.Collections[0].Label != "Paper" {
		t.Fatalf("collections = %+v", a.Collections)
	}
	if len(a.ServicesDown) != 1 {
		t.Fatalf("services = %+v", a.ServicesDown)
	}
}

func TestAgendaLeavesAFailingPartEmpty(t *testing.T) {
	src := fakeAgendaSource{eventsErr: errors.New("caldav down"), down: []string{"NAS"}}
	a := NewAgenda(func() AgendaSource { return src }, &stepClock{now: time.Now()}).Agenda(context.Background())
	if a.Events != nil || len(a.ServicesDown) != 1 {
		t.Fatalf("agenda = %+v", a)
	}
}

func TestAgendaReportsAMissingCalendar(t *testing.T) {
	src := fakeAgendaSource{eventsErr: domain.ErrNoCalendar}
	a := NewAgenda(func() AgendaSource { return src }, &stepClock{now: time.Now()}).Agenda(context.Background())
	if !a.CalendarMissing || a.Events != nil {
		t.Fatalf("agenda = %+v", a)
	}
}

func TestAgendaIsEmptyWithoutSource(t *testing.T) {
	a := NewAgenda(func() AgendaSource { return nil }, &stepClock{now: time.Now()}).Agenda(context.Background())
	if a.Events != nil || a.Todos != nil || a.Collections != nil || a.ServicesDown != nil {
		t.Fatalf("agenda = %+v", a)
	}
}
