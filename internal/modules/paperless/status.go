package paperless

import (
	"context"
	"errors"
	"fmt"

	"waylight/internal/modules"
	"waylight/internal/modules/paperless/domain"
	"waylight/internal/shared/kernel"
)

// ConnectionStatus implements modules.StatusReporter (#592).
func (m *Module) ConnectionStatus(ctx context.Context) modules.ConnectionStatus {
	o, err := m.uc.Inbox(ctx, nil)
	if err == nil {
		err = trouble(o)
	}
	return modules.StatusOf(err, domain.ErrNotConfigured)
}

// trouble picks what to report: a refused token first, since it needs the
// person to act, then any other failure.
func trouble(o domain.Overview) error {
	var first error
	for _, s := range o.Sources {
		if errors.Is(s.Err, kernel.ErrTargetAuth) {
			return fmt.Errorf("%w: %w", explain(s.Err), kernel.ErrTargetAuth)
		}
		if first == nil {
			first = s.Err
		}
	}
	return explain(first)
}
