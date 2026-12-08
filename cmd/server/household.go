package main

import (
	"context"

	"waylight/internal/modules"
	"waylight/internal/modules/calendar"
	"waylight/internal/modules/dashboard/usecase"
	"waylight/internal/modules/shopping"
	"waylight/internal/shared/kernel"
)

// household sets up the shared records of a household template such as
// Family (#871), so the dashboard imports no other module.
type household struct {
	shop     *shopping.Module
	calendar *calendar.Module
}

func householdSetup(registry *modules.Registry) usecase.SharedSetup {
	var h household
	for _, m := range registry.All() {
		switch m := m.(type) {
		case *shopping.Module:
			h.shop = m
		case *calendar.Module:
			h.calendar = m
		}
	}
	return h
}

// Widget implements usecase.SharedSetup:
//
//   - shopping: the list named after the tab with this visibility becomes
//     the applier's current list; it is created once and reused by every
//     member who applies the template, so they all tick off the same list;
//   - board: new notes of the widget default to this visibility.
func (h household) Widget(ctx context.Context, kind, tabName string, v kernel.Visibility) (map[string]any, error) {
	switch kind {
	case "shopping":
		if h.shop == nil {
			return nil, nil
		}
		return nil, h.shop.UseSharedList(ctx, tabName, v)
	case "board":
		return map[string]any{"visibility": string(v)}, nil
	}
	return nil, nil
}

// CheckCalendar implements usecase.SharedSetup.
func (h household) CheckCalendar(ctx context.Context, subscriptionID string, v kernel.Visibility) error {
	if h.calendar == nil {
		return nil
	}
	return h.calendar.CheckShareSubscription(ctx, subscriptionID, v)
}

// Calendar implements usecase.SharedSetup.
func (h household) Calendar(ctx context.Context, subscriptionID string, v kernel.Visibility) error {
	if h.calendar == nil {
		return nil
	}
	return h.calendar.ShareSubscription(ctx, subscriptionID, v)
}
