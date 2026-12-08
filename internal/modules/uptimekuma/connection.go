package uptimekuma

import (
	"context"
	"errors"

	"waylight/internal/modules"
	"waylight/internal/modules/uptimekuma/domain"
	"waylight/internal/modules/uptimekuma/usecase"
	"waylight/internal/shared/kernel"
)

const (
	// serviceName names the connections of the integrations module.
	serviceName = "uptimekuma"
	fieldAPIKey = "apiKey"
	title       = "Uptime Kuma"
)

// connectionSpec declares the service; the check reads the monitors like
// the widget does.
func connectionSpec(reader usecase.Reader) modules.ConnectionSpec {
	return modules.ConnectionSpec{
		Service: serviceName, Title: title,
		Fields: []modules.CredentialField{{Name: fieldAPIKey, Secret: true}},
		Check: func(ctx context.Context, url string, cred map[string]string) error {
			s, err := domain.NewSource("", url, cred[fieldAPIKey])
			if err != nil {
				return err
			}
			_, err = reader.Monitors(ctx, s)
			return explain(err)
		},
	}
}

// explain words a failed read for the setup assistant and the status.
func explain(err error) error {
	var public *kernel.PublicError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &public):
		return public
	case errors.Is(err, kernel.ErrTargetAuth):
		return domain.ErrKeyRefused
	}
	return kernel.SetupFailure(title, err)
}

// connections adapts the integrations module to usecase.Connections.
type connections struct{ r modules.ConnectionDirectory }

// IDs implements usecase.Connections.
func (c connections) IDs(ctx context.Context) ([]string, error) {
	return c.r.ConnectionIDs(ctx, serviceName)
}

// Source implements usecase.Connections.
func (c connections) Source(ctx context.Context, id string) (domain.Source, error) {
	rc, err := c.r.ResolveConnection(ctx, serviceName, id)
	if err != nil {
		return domain.Source{}, err
	}
	return domain.NewSource(rc.Name, rc.URL, rc.Credential[fieldAPIKey])
}
