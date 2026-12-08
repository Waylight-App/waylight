package downloads

import (
	"context"
	"errors"

	"waylight/internal/modules"
	"waylight/internal/modules/downloads/domain"
	"waylight/internal/modules/downloads/usecase"
	"waylight/internal/shared/kernel"
)

// Names of the credential fields of the connections.
const (
	fieldUsername = "username"
	fieldPassword = "password"
	fieldAPIKey   = "apiKey"
)

// secretField is the field that holds a client's password or key.
func secretField(c domain.Client) string {
	if c == domain.ClientSABnzbd {
		return fieldAPIKey
	}
	return fieldPassword
}

func source(c domain.Client, name, url string, cred map[string]string) (domain.Source, error) {
	return domain.NewSource(c, name, url, cred[fieldUsername], cred[secretField(c)])
}

// connectionSpecs declares one service per client; the check reads the
// queue like the widget does.
func connectionSpecs(clients map[domain.Client]usecase.Client) []modules.ConnectionSpec {
	out := make([]modules.ConnectionSpec, 0, len(clients))
	for _, c := range domain.Clients() {
		fields := []modules.CredentialField{{Name: secretField(c), Secret: true}}
		if c == domain.ClientQBittorrent {
			fields = append([]modules.CredentialField{{Name: fieldUsername}}, fields...)
		}
		out = append(out, modules.ConnectionSpec{
			Service: string(c), Title: c.Title(), Fields: fields,
			Check: func(ctx context.Context, url string, cred map[string]string) error {
				s, err := source(c, "", url, cred)
				if err != nil {
					return err
				}
				_, err = clients[c].Snapshot(ctx, s)
				return explain(c, err)
			},
		})
	}
	return out
}

// explain words a failed check for the setup assistant.
func explain(c domain.Client, err error) error {
	var public *kernel.PublicError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &public):
		return public
	case c == domain.ClientQBittorrent && errors.Is(err, kernel.ErrTargetAuth):
		return domain.ErrLoginRefused
	}
	return kernel.SetupFailure(c.Title(), err)
}

// connections adapts the integrations module to usecase.Connections.
type connections struct{ r modules.ConnectionDirectory }

// IDs implements usecase.Connections.
func (c connections) IDs(ctx context.Context) ([]string, error) {
	var out []string
	for _, client := range domain.Clients() {
		ids, err := c.r.ConnectionIDs(ctx, string(client))
		if err != nil {
			return nil, err
		}
		out = append(out, ids...)
	}
	return out, nil
}

// Source implements usecase.Connections; a connection may be of either
// client.
func (c connections) Source(ctx context.Context, id string) (domain.Source, error) {
	for _, client := range domain.Clients() {
		rc, err := c.r.ResolveConnection(ctx, string(client), id)
		if errors.Is(err, modules.ErrNoConnection) {
			continue
		}
		if err != nil {
			return domain.Source{}, err
		}
		return source(client, rc.Name, rc.URL, rc.Credential)
	}
	return domain.Source{}, modules.ErrNoConnection
}
