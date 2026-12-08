package truenas

import (
	"context"
	"crypto/tls"
	"errors"

	"waylight/internal/modules"
	"waylight/internal/modules/truenas/domain"
	"waylight/internal/modules/truenas/usecase"
	"waylight/internal/shared/kernel"
)

const (
	service = "truenas"
	title   = "TrueNAS"
)

// Names of the credential fields of the connections.
const (
	fieldUsername    = "username"
	fieldAPIKey      = "apiKey"
	fieldFingerprint = "fingerprint"
)

func source(name, url string, cred map[string]string) (domain.Source, error) {
	return domain.NewSource(name, url, cred[fieldUsername], cred[fieldAPIKey], cred[fieldFingerprint])
}

// connectionSpec declares the service; the check reads like the widget does.
func connectionSpec(uc usecase.Systems) modules.ConnectionSpec {
	return modules.ConnectionSpec{
		Service: service, Title: title,
		Fields: []modules.CredentialField{
			{Name: fieldUsername},
			{Name: fieldAPIKey, Secret: true},
			{Name: fieldFingerprint, Optional: true},
		},
		Check: func(ctx context.Context, url string, cred map[string]string) error {
			s, err := source("", url, cred)
			if err != nil {
				return err
			}
			return explain(uc.Check(ctx, s))
		},
	}
}

// explain words a failed read for the setup assistant and the status. The
// TLS failures are named here, since the general wording suggests http://,
// which TrueNAS must not get an API key over.
func explain(err error) error {
	var (
		public      *kernel.PublicError
		certificate *tls.CertificateVerificationError
		plain       tls.RecordHeaderError
	)
	switch {
	case err == nil:
		return nil
	case errors.As(err, &public):
		return public
	case errors.As(err, &certificate):
		return domain.ErrCertificate
	case errors.As(err, &plain):
		return domain.ErrNoTLS
	case errors.Is(err, kernel.ErrTargetAuth):
		return domain.ErrRefused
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
	return source(rc.Name, rc.URL, rc.Credential)
}
