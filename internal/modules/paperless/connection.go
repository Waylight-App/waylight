package paperless

import (
	"context"
	"errors"

	"waylight/internal/modules"
	"waylight/internal/modules/paperless/domain"
	"waylight/internal/modules/paperless/usecase"
	"waylight/internal/shared/kernel"
)

const (
	// service names the connections of the integrations module.
	service    = "paperless"
	title      = "Paperless-ngx"
	fieldToken = "token"
)

// connectionSpec declares the service; the check reads the inbox like the
// widget does.
func connectionSpec(uc usecase.Archive) modules.ConnectionSpec {
	return modules.ConnectionSpec{
		Service: service, Title: title,
		Fields: []modules.CredentialField{{Name: fieldToken, Secret: true}},
		Check: func(ctx context.Context, url string, cred map[string]string) error {
			s, err := domain.NewSource("", url, cred[fieldToken])
			if err != nil {
				return err
			}
			return explain(uc.Check(ctx, s))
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
	}
	return kernel.SetupFailure(title, err)
}

// connections adapts the integrations module to usecase.Connections.
type connections struct{ r modules.ConnectionDirectory }

// IDs implements usecase.Connections.
func (c connections) IDs(ctx context.Context) ([]string, error) {
	return c.r.ConnectionIDs(ctx, service)
}

// Source implements usecase.Connections.
func (c connections) Source(ctx context.Context, id string) (domain.Source, error) {
	rc, err := c.r.ResolveConnection(ctx, service, id)
	if err != nil {
		return domain.Source{}, err
	}
	return domain.NewSource(rc.Name, rc.URL, rc.Credential[fieldToken])
}
