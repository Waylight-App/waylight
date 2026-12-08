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
// refusal, since it needs the person to act, then any other failure.
// Troubled pools and urgent alerts are listed first, so the counts index
// them. With several connections the system is named.
func trouble(o domain.Overview) error {
	several := len(o.Sources) > 1
	if o.Troubled > 0 {
		names := make([]string, 0, maxNamed)
		for _, p := range o.Pools[:min(o.Troubled, maxNamed, len(o.Pools))] {
			name := p.Name
			if several {
				name += " (" + p.Source + ")"
			}
			names = append(names, name)
		}
		list := strings.Join(names, ", ")
		if more := o.Troubled - len(names); more > 0 {
			list += fmt.Sprintf(" +%d", more)
		}
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Pools with problems: {names}.", "names", list)
	}
	if o.Urgent > 0 && len(o.Alerts) > 0 {
		text := o.Alerts[0].Text
		if several {
			text = o.Alerts[0].Source + ": " + text
		}
		if o.Urgent > 1 {
			text += fmt.Sprintf(" +%d", o.Urgent-1)
		}
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "TrueNAS alert: {text}", "text", text)
	}
	var first *domain.SourceStatus
	for _, s := range o.Sources {
		if errors.Is(s.Err, kernel.ErrTargetAuth) {
			return fmt.Errorf("%w: %w", failure(s, several), kernel.ErrTargetAuth)
		}
		if first == nil && s.Err != nil {
			first = &s
		}
	}
	if first == nil {
		return nil
	}
	return failure(*first, several)
}

// failure words why one system was not read. Among several it names the
// system instead: a translated reason cannot carry the name.
func failure(s domain.SourceStatus, several bool) error {
	if several {
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "{name} could not be read. Test its connection to see why.", "name", s.Name)
	}
	return explain(s.Err)
}
