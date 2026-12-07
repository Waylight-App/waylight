package usecase

import (
	"context"
	"testing"
	"time"

	"waylight/internal/modules/todos/domain"
)

func TestSeedSampleData(t *testing.T) {
	ctx := context.Background()
	repo := &memRepo{m: map[string]domain.Todo{}}
	d := Deps{Repo: repo, Clock: &clk{t: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}, IDs: &ids{}}
	for range 2 {
		if err := NewSeedSampleData(d).Execute(ctx); err != nil {
			t.Fatal(err)
		}
	}
	open, _ := NewListTodos(d).Execute(ctx, "", false)
	all, _ := NewListTodos(d).Execute(ctx, "", true)
	if len(open) != 4 || len(all) != 5 {
		t.Fatalf("expected 4 open and 5 total to-dos, got %d/%d", len(open), len(all))
	}
}

func TestLocalizeSampleData(t *testing.T) {
	ctx := context.Background()
	repo := &memRepo{m: map[string]domain.Todo{}}
	d := Deps{Repo: repo, Clock: &clk{t: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}, IDs: &ids{}}
	if err := NewSeedSampleData(d).Execute(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := NewCreateTodo(d).Execute(ctx, TodoInput{Title: "Buy milk"}); err != nil {
		t.Fatal(err)
	}
	for _, language := range []string{"de", "en"} {
		if err := NewLocalizeSampleData(d).Execute(ctx, language); err != nil {
			t.Fatal(err)
		}
		titles := map[string]bool{}
		for _, todo := range repo.m {
			titles[todo.Title()] = true
		}
		want := sampleTitles[1].de
		if language == "en" {
			want = sampleTitles[1].en
		}
		if !titles[want] || !titles["Buy milk"] || len(titles) != len(sampleTitles)+1 {
			t.Fatalf("%s: %v", language, titles)
		}
	}
}
