package usecase

import (
	"context"
	"errors"
	"testing"

	licence "waylight/ee/licence/domain"
	"waylight/ee/policies/domain"
)

type store struct {
	set domain.Settings
	err error
}

func (s *store) Load(context.Context) (domain.Settings, error)     { return s.set, s.err }
func (s *store) Save(_ context.Context, set domain.Settings) error { s.set = set; return nil }

type licensing struct {
	level licence.Level
	err   error
}

func (l licensing) CheckLevel(context.Context, string) (licence.Level, error) { return l.level, l.err }

func TestCurrentFailsClosed(t *testing.T) {
	saved := domain.Settings{RequireSecondFactor: true}
	broken := errors.New("database locked")
	for _, c := range []struct {
		name    string
		lic     licensing
		store   *store
		want    domain.Settings
		wantErr bool
	}{
		{"licensed", licensing{level: licence.LevelFull}, &store{set: saved}, saved, false},
		{"expired key keeps the rules", licensing{level: licence.LevelRead}, &store{set: saved}, saved, false},
		{"no licence means no policies", licensing{level: licence.LevelNone}, &store{set: saved}, domain.Settings{}, false},
		{"unreadable licence", licensing{err: broken}, &store{set: saved}, domain.Settings{}, true},
		{"unreadable policies", licensing{level: licence.LevelFull}, &store{err: broken}, domain.Settings{}, true},
	} {
		got, err := New(Deps{Store: c.store, Licensing: c.lic}).Current(context.Background())
		if (err != nil) != c.wantErr || got.RequireSecondFactor != c.want.RequireSecondFactor {
			t.Errorf("%s: %+v %v", c.name, got, err)
		}
	}
}
