package portainer

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"waylight/internal/modules"
	"waylight/internal/modules/portainer/domain"
	"waylight/internal/shared/kernel"
)

// maxNamed bounds the names in an attention entry; the widget lists them
// all.
const maxNamed = 3

// ConnectionStatus implements modules.StatusReporter (#592). Unreachable
// environments and failed containers are reported here too, which puts them
// on the attention list.
func (m *Module) ConnectionStatus(ctx context.Context) modules.ConnectionStatus {
	o, err := m.uc.Overview(ctx, nil)
	if err == nil {
		err = trouble(o)
	}
	return modules.StatusOf(err, domain.ErrNotConfigured)
}

// trouble picks what to report: unreachable environments, then failed
// containers, then a refusal, since it needs the person to act, then any
// other failure. With several connections the Portainer is named.
func trouble(o domain.Overview) error {
	several := len(o.Sources) > 1
	var down, unreadable, failed, counted names
	for _, e := range o.Environments {
		env := e.Name
		if several {
			env += ", " + e.Source
		}
		switch {
		case e.State == domain.StateDown:
			down.add(env)
		case e.State == domain.StateUnreadable:
			unreadable.add(env)
		case e.Problems == 0:
		case e.CountsOnly:
			counted.add(env)
		default:
			// The troubled containers are listed first; those beyond the
			// listed ones are only counted.
			for _, c := range e.Containers[:min(e.Problems, len(e.Containers))] {
				failed.add(c.Name + " (" + env + ")")
			}
			failed.total += max(e.Problems-len(e.Containers), 0)
		}
	}
	switch {
	case down.total > 0:
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Environments not reachable: {names}.", "names", down.String())
	case failed.total > 0:
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Containers with problems: {names}.", "names", failed.String())
	case counted.total > 0:
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Unhealthy containers in: {names}.", "names", counted.String())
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
	switch {
	case first != nil:
		return failure(*first, several)
	case unreadable.total > 0:
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "Environments that could not be read: {names}.", "names", unreadable.String())
	}
	return nil
}

// names collects the first few names and counts all of them.
type names struct {
	listed []string
	total  int
}

func (n *names) add(name string) {
	if len(n.listed) < maxNamed {
		n.listed = append(n.listed, name)
	}
	n.total++
}

// String implements fmt.Stringer.
func (n names) String() string {
	out := strings.Join(n.listed, "; ")
	if more := n.total - len(n.listed); more > 0 {
		out += fmt.Sprintf(" +%d", more)
	}
	return out
}

// failure words why one Portainer was not read. Among several it names the
// Portainer instead: a translated reason cannot carry the name.
func failure(s domain.SourceStatus, several bool) error {
	if several {
		return kernel.NewPublicErrorf(kernel.ErrUnavailable, "{name} could not be read. Test its connection to see why.", "name", s.Name)
	}
	return explain(s.Err)
}
