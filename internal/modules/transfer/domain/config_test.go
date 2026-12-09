package domain

import (
	"errors"
	"testing"

	"waylight/internal/shared/kernel"
)

func TestExpandEnv(t *testing.T) {
	env := map[string]string{"HOME_DOMAIN": "example.org", "EMPTY": ""}
	lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	for in, want := range map[string]string{
		"https://jf.${HOME_DOMAIN}/": "https://jf.example.org/",
		"a${EMPTY}b":                 "ab",
		"literal $${HOME_DOMAIN}":    "literal ${HOME_DOMAIN}",
		"no refs, $5 and {x}":        "no refs, $5 and {x}",
	} {
		if got, err := ExpandEnv(in, lookup); err != nil || got != want {
			t.Errorf("%q: got %q, %v", in, got, err)
		}
	}
	if _, err := ExpandEnv("${NOPE}", lookup); !errors.Is(err, kernel.ErrInvalid) {
		t.Fatalf("unset variable: %v", err)
	}
}

func TestCheckConfigVersion(t *testing.T) {
	if CheckConfigVersion(1) != nil || CheckConfigVersion(2) == nil || CheckConfigVersion(0) == nil {
		t.Fatal("only version 1 is supported")
	}
}

func TestEscapeEnvSurvivesApplying(t *testing.T) {
	set := func(string) (string, bool) { return "value", true }
	for _, s := range []string{"${NAME}", "$${NAME}", "a${A}${B}b", "${not valid}", "$"} {
		escaped := EscapeEnv(map[string]any{"v": []any{s, 1}}).(map[string]any)["v"].([]any)
		got, err := ExpandEnv(escaped[0].(string), set)
		if err != nil || got != s || escaped[1] != 1 {
			t.Errorf("%q: %q %v", s, got, err)
		}
	}
}

func TestUploadLimit(t *testing.T) {
	if UploadLimit("Homarr") != MaxBackupBytes || UploadLimit("homepage") != MaxConfigBytes {
		t.Fatal("only Homarr backups may be larger")
	}
}
