package reverseproxy

import (
	"context"
	"errors"

	"waylight/internal/modules"
	"waylight/internal/modules/reverseproxy/domain"
	"waylight/internal/modules/reverseproxy/usecase"
	"waylight/internal/shared/kernel"
)

// Names of the credential fields of the connections.
const (
	fieldUsername = "username"
	fieldPassword = "password"
)

func source(p domain.Proxy, name, url string, cred map[string]string) (domain.Source, error) {
	return domain.NewSource(p, name, url, cred[fieldUsername], cred[fieldPassword])
}

// connectionSpecs declares one service per proxy; the check reads like the
// widget does.
func connectionSpecs(readers map[domain.Proxy]usecase.Reader) []modules.ConnectionSpec {
	out := make([]modules.ConnectionSpec, 0, len(readers))
	for _, p := range domain.Proxies() {
		// Traefik's API may be open inside the home network.
		optional := p == domain.ProxyTraefik
		out = append(out, modules.ConnectionSpec{
			Service: string(p), Title: p.Title(),
			Fields: []modules.CredentialField{
				{Name: fieldUsername, Optional: optional},
				{Name: fieldPassword, Secret: true, Optional: optional},
			},
			Check: func(ctx context.Context, url string, cred map[string]string) error {
				s, err := source(p, "", url, cred)
				if err != nil {
					return err
				}
				_, err = readers[p].Snapshot(ctx, s)
				return explain(p, err)
			},
		})
	}
	return out
}

// explain words a failed read for the setup assistant and the status.
func explain(p domain.Proxy, err error) error {
	var public *kernel.PublicError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &public):
		return public
	case errors.Is(err, kernel.ErrTargetAuth) && p == domain.ProxyTraefik:
		return domain.ErrTraefikRefused
	case errors.Is(err, kernel.ErrTargetAuth):
		return domain.ErrNginxManagerRefused
	}
	return kernel.SetupFailure(p.Title(), err)
}

// connections adapts the integrations module to usecase.Connections.
type connections struct{ r modules.ConnectionDirectory }

// IDs implements usecase.Connections.
func (c connections) IDs(ctx context.Context) ([]string, error) {
	var out []string
	for _, p := range domain.Proxies() {
		ids, err := c.r.ConnectionIDs(ctx, string(p))
		if err != nil {
			return nil, err
		}
		out = append(out, ids...)
	}
	return out, nil
}

// Source implements usecase.Connections; a connection may be of either
// proxy.
func (c connections) Source(ctx context.Context, id string) (domain.Source, error) {
	for _, p := range domain.Proxies() {
		rc, err := c.r.ResolveConnection(ctx, string(p), id)
		if errors.Is(err, modules.ErrNoConnection) {
			continue
		}
		if err != nil {
			return domain.Source{}, err
		}
		return source(p, rc.Name, rc.URL, rc.Credential)
	}
	return domain.Source{}, modules.ErrNoConnection
}
