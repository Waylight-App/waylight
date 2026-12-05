package usecase

import (
	"context"
	"testing"
	"time"

	"waylight/internal/modules/onboarding/domain"
)

type memRepo struct{ s domain.State }

func (m *memRepo) Load(context.Context) (domain.State, error)   { return m.s, nil }
func (m *memRepo) Save(_ context.Context, s domain.State) error { m.s = s; return nil }

type clk struct{}

func (clk) Now() time.Time { return time.Unix(42, 0) }

func TestOnboarding(t *testing.T) {
	ctx := context.Background()
	uc := NewOnboarding(&memRepo{}, clk{}, nil)
	if s, _ := uc.Status(ctx); s.Completed {
		t.Fatal("fresh state must be pending")
	}
	if s, _ := uc.Complete(ctx); !s.Completed || s.CompletedAt.Unix() != 42 {
		t.Fatalf("complete: %+v", s)
	}
	if s, _ := uc.Restart(ctx); s.Completed {
		t.Fatal("restart failed")
	}
	if s, err := uc.Resume(ctx, "profile"); err != nil || s.Completed || s.Step != "profile" {
		t.Fatalf("resume: %+v %v", s, err)
	}
	if _, err := uc.Resume(ctx, ""); err == nil {
		t.Fatal("an empty step must be rejected")
	}
}

func TestLocalizeSamples(t *testing.T) {
	var got string
	uc := NewOnboarding(&memRepo{}, clk{}, func(_ context.Context, language string) error {
		got = language
		return nil
	})
	if err := uc.LocalizeSamples(context.Background(), "de"); err != nil || got != "de" {
		t.Fatalf("err %v, language %q", err, got)
	}
	if err := uc.LocalizeSamples(context.Background(), "fr"); err == nil {
		t.Fatal("unsupported language accepted")
	}
	if err := NewOnboarding(&memRepo{}, clk{}, nil).LocalizeSamples(context.Background(), "de"); err != nil {
		t.Fatalf("without sample data: %v", err)
	}
}
