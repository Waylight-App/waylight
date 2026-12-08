package portainer

import (
	"context"
	"crypto/tls"
	"errors"

	"waylight/internal/modules"
	"waylight/internal/modules/portainer/domain"
	"waylight/internal/modules/portainer/usecase"
	"waylight/internal/shared/kernel"
)

const (
	service = "portainer"
	title   = "Portainer"
)

// Names of the credential fields of the connections.
const (
	fieldToken       = "token"
	fieldFingerprint = "fingerprint"
)

func source(name, url string, cred map[string]string) (domain.Source, error) {
	return domain.NewSource(name, url, cred[fieldToken], cred[fieldFingerprint])
}

// connectionSpec declares the service; the check lists the environments like
// the widget does.
func connectionSpec(uc usecase.Portainers) modules.ConnectionSpec {
	return modules.ConnectionSpec{
		Service: service, Title: title,
		Fields: []modules.CredentialField{
			{Name: fieldToken, Secret: true},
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

// explain words a failed read for the setup assistant and the status. An
// untrusted certificate is named here, since Portainer comes with a
// self-signed one and the fingerprint is the way to trust it.
func explain(err error) error {
	var (
		public      *kernel.PublicError
		certificate *tls.CertificateVerificationError
	)
	switch {
	case err == nil:
		return nil
	case errors.As(err, &public):
		return public
	case errors.As(err, &certificate):
		return domain.ErrCertificate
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
