package presenter

import (
	"encoding/json"
	"testing"
	"time"

	"waylight/internal/modules/weather/domain"
)

func TestAgendaWritesDaysAndEmptyLists(t *testing.T) {
	day := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	dto := Agenda(domain.Agenda{
		Todos:       []domain.AgendaTodo{{Title: "Taxes", Due: day}},
		Collections: []domain.AgendaCollection{{Label: "Paper", Days: []time.Time{day}}},
	})
	b, err := json.Marshal(dto)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"events":[],"todos":[{"title":"Taxes","due":"2026-12-03"}],"collections":[{"label":"Paper","days":["2026-12-03"]}],"servicesDown":[]}`
	if string(b) != want {
		t.Fatalf("got %s", b)
	}
}
