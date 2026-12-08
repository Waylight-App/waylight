// Package gateway reads the embed widgets of the dashboard.
package gateway

import (
	"context"
	"encoding/json"

	"waylight/internal/modules/embed/usecase"
)

// Widgets turns the dashboard's stored settings into the use case's port.
// Settings that are not a JSON object name no address.
func Widgets(read func(ctx context.Context, id string) (kind, config string, err error)) usecase.Widgets {
	return func(ctx context.Context, id string) (usecase.Widget, error) {
		kind, config, err := read(ctx, id)
		if err != nil {
			return usecase.Widget{}, err
		}
		var cfg struct {
			URL string `json:"url"`
		}
		if json.Unmarshal([]byte(config), &cfg) != nil {
			cfg.URL = ""
		}
		return usecase.Widget{Kind: kind, URL: cfg.URL}, nil
	}
}
