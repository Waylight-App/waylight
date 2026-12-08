package reverseproxy

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"waylight/internal/modules"
	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/shared/kernel"
)

// maxNamed bounds the names in an attention entry; the widget lists them
// all.
const maxNamed = 3

// ConnectionStatus implements modules.StatusReporter (#592). Hosts with
// errors and ending certificates are reported here too, which puts them on
// the attention list.
func (m *Module) ConnectionStatus(ctx context.Context) modules.ConnectionStatus {
	o, err := m.uc.Overview(ctx, nil)
	if err == nil {
		err = trouble(o)
	}
	return modules.StatusOf(err, domain.ErrNotConfigured)
}

// trouble picks what to report: hosts with errors, then certificates, then a
// refused sign-in, since it needs the person to act, then any other failure.
// Errors and ending certificates are listed first, so the counts index them.
func trouble(o domain.Overview) error {
	if o.Errors > 0 {
		names := make([]string, 0, maxNamed)
		for _, h := range o.Hosts[:min(o.Errors, maxNamed, len(o.Hosts))] {
			names = append(names, h.Name)
		}
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Errors on: {names}.", "names", list(names, o.Errors))
	}
	if o.Expiring > 0 {
		names := make([]string, 0, maxNamed)
		for _, c := range o.Certificates[:min(o.Expiring, maxNamed, len(o.Certificates))] {
			names = append(names, c.Name)
		}
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Certificates expired or expiring: {names}.", "names", list(names, o.Expiring))
	}
	var first *domain.SourceStatus
	for _, s := range o.Sources {
		if errors.Is(s.Err, kernel.ErrTargetAuth) {
			return fmt.Errorf("%w: %w", explain(s.Proxy, s.Err), kernel.ErrTargetAuth)
		}
		if first == nil && s.Err != nil {
			first = &s
		}
	}
	if first == nil {
		return nil
	}
	return explain(first.Proxy, first.Err)
}

// list joins the names and counts the ones left out.
func list(names []string, total int) string {
	out := strings.Join(names, ", ")
	if more := total - len(names); more > 0 {
		out += fmt.Sprintf(" +%d", more)
	}
	return out
}
