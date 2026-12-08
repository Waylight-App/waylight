package uptimekuma

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"waylight/internal/modules"
	"waylight/internal/modules/uptimekuma/domain"
	"waylight/internal/shared/kernel"
)

// maxNamed bounds the monitors named in an attention entry; the widget
// lists them all.
const maxNamed = 3

// ConnectionStatus implements modules.StatusReporter (#592). Monitors that
// are down are reported here too, which puts them on the attention list.
func (m *Module) ConnectionStatus(ctx context.Context) modules.ConnectionStatus {
	o, err := m.uc.Monitors(ctx, nil)
	if err == nil {
		err = trouble(o)
	}
	return modules.StatusOf(err, domain.ErrNotConfigured)
}

// trouble picks what to report: monitors that are down first, then a
// refused key, since it needs the person to act, then any other failure.
func trouble(o domain.Overview) error {
	if o.Down > 0 {
		return downError(o)
	}
	var first error
	for _, s := range o.Sources {
		if errors.Is(s.Err, kernel.ErrTargetAuth) {
			return fmt.Errorf("%w: %w", domain.ErrKeyRefused, kernel.ErrTargetAuth)
		}
		if first == nil {
			first = s.Err
		}
	}
	return explain(first)
}

// downError names the monitors that are down; they are listed first.
func downError(o domain.Overview) error {
	named := o.Monitors[:min(o.Down, maxNamed, len(o.Monitors))]
	names := make([]string, len(named))
	for i, mon := range named {
		names[i] = mon.Name
	}
	list := strings.Join(names, ", ")
	if more := o.Down - len(named); more > 0 {
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Down: {names} and {count} more.", "names", list, "count", more)
	}
	return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Down: {names}.", "names", list)
}
