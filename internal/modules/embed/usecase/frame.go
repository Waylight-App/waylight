package usecase

import (
	"context"

	"waylight/internal/modules/embed/domain"
	"waylight/internal/shared/kernel"
)

// WidgetKind is the dashboard widget the module backs.
const WidgetKind = "embed"

// ErrNotFound is returned for a widget that does not exist, is not visible to
// the account or frames nothing.
var ErrNotFound = kernel.NewPublicError(kernel.ErrNotFound, "There is no embedded page for this widget.")

// Widget is what the module needs to know about a dashboard widget.
type Widget struct {
	Kind string
	// URL is the configured address, "" when none is set.
	URL string
}

// Widgets reads a widget the account of ctx may see (output port).
type Widgets func(ctx context.Context, id string) (Widget, error)

// Frame returns the page an embed widget shows (input port). ownHosts are the
// hosts Waylight is reached under.
type Frame interface {
	Execute(ctx context.Context, widgetID string, ownHosts ...string) (domain.Address, error)
}

type frame struct{ widgets Widgets }

// NewFrame returns the Frame use case.
func NewFrame(widgets Widgets) Frame { return &frame{widgets: widgets} }

// Execute implements Frame.
func (uc *frame) Execute(ctx context.Context, widgetID string, ownHosts ...string) (domain.Address, error) {
	w, err := uc.widgets(ctx, widgetID)
	if err != nil {
		return domain.Address{}, err
	}
	if w.Kind != WidgetKind || w.URL == "" {
		return domain.Address{}, ErrNotFound
	}
	return domain.NewAddress(w.URL, ownHosts...)
}
