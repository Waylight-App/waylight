package truenas

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"waylight/internal/modules"
	"waylight/internal/modules/truenas/domain"
	"waylight/internal/shared/kernel"
)

// maxNamed bounds the pools named in an attention entry; the widget lists
// them all.
const maxNamed = 3

// ConnectionStatus implements modules.StatusReporter (#592). Troubled pools
// and alerts are reported here too, which puts them on the attention list.
func (m *Module) ConnectionStatus(ctx context.Context) modules.ConnectionStatus {
	o, err := m.uc.Overview(ctx, nil)
	if err == nil {
		err = trouble(o)
	}
	return modules.StatusOf(err, domain.ErrNotConfigured)
}

// trouble picks what to report: pools with problems, then alerts, then a
// refused key, since it needs the person to act, then any other failure.
// Troubled pools and urgent alerts are listed first, so the counts index
// them.
func trouble(o domain.Overview) error {
	if o.Troubled > 0 {
		names := make([]string, 0, maxNamed)
		for _, p := range o.Pools[:min(o.Troubled, maxNamed, len(o.Pools))] {
			names = append(names, p.Name)
		}
		list := strings.Join(names, ", ")
		if more := o.Troubled - len(names); more > 0 {
			list += fmt.Sprintf(" +%d", more)
		}
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Pools with problems: {names}.", "names", list)
	}
	if o.Urgent > 0 && len(o.Alerts) > 0 {
		text := o.Alerts[0].Text
		if o.Urgent > 1 {
			text += fmt.Sprintf(" +%d", o.Urgent-1)
		}
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "TrueNAS alert: {text}", "text", text)
	}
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
