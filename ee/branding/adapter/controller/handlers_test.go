package controller

import (
	"encoding/json"
	"testing"
	"time"

	"waylight/ee/branding/usecase"
)

func TestDTOListsEmptyCollections(t *testing.T) {
	for name, v := range map[string]usecase.View{
		"nil":   {},
		"empty": {Assets: map[string]time.Time{}, Warnings: []string{}},
	} {
		raw, err := json.Marshal(dto(v))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, ok := got["assets"].(map[string]any); !ok {
			t.Errorf("%s: assets = %v, want an object", name, got["assets"])
		}
		if _, ok := got["warnings"].([]any); !ok {
			t.Errorf("%s: warnings = %v, want an array", name, got["warnings"])
		}
	}
}
