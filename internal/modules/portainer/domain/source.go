package domain

import (
	"cmp"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"

	"waylight/internal/shared/kernel"
)

// fingerprintBytes is the length of a SHA-256 certificate fingerprint.
const fingerprintBytes = 32

// Errors a person can act on.
var (
	ErrNotConfigured      = kernel.NewPublicError(kernel.ErrNotFound, "No Portainer connection is set up yet.")
	ErrRefused            = kernel.NewPublicError(kernel.ErrInvalid, "Portainer does not accept the access token. Check that it was copied completely and still exists.")
	ErrPermission         = kernel.NewPublicError(kernel.ErrInvalid, "The user of the access token may not read the environments in Portainer.")
	ErrAccessDenied       = kernel.NewPublicError(kernel.ErrInvalid, "Access was denied before Portainer saw the token. Check what protects this address, such as a proxy in front of Portainer.")
	ErrTokenMissing       = kernel.NewPublicError(kernel.ErrInvalid, "Portainer needs an access token.")
	ErrInvalidFingerprint = kernel.NewPublicError(kernel.ErrInvalid, "The certificate fingerprint has to be a SHA-256 value of 64 hexadecimal characters.")
	ErrFingerprintNoTLS   = kernel.NewPublicError(kernel.ErrInvalid, "A certificate fingerprint needs an https:// address.")
	ErrCertificate        = kernel.NewPublicError(kernel.ErrInvalid, "The certificate of Portainer is not trusted. Check the SHA-256 fingerprint, or give Portainer a certificate this server trusts.")
	ErrNeedsHTTPS         = kernel.NewPublicError(kernel.ErrInvalid, "Portainer did not accept the request over http. Try the https:// address.")
	ErrNoTLS              = kernel.NewPublicError(kernel.ErrInvalid, "This address does not speak https. Try the http:// address, by default on port 9000, or the https port, by default 9443.")
	ErrRedirect           = kernel.NewPublicError(kernel.ErrInvalid, "This address redirects elsewhere. Enter the address Portainer is reached at, usually with https://.")
	ErrServer             = kernel.NewPublicError(kernel.ErrUnavailable, "Portainer answers with a server error. Try again later.")
	ErrBusy               = kernel.NewPublicError(kernel.ErrUnavailable, "Portainer refuses further requests for now. Try again later.")
	ErrUnreadable         = kernel.NewPublicError(kernel.ErrUnavailable, "Portainer could not be read.")
	ErrAnswerTooLarge     = kernel.NewPublicError(kernel.ErrUnavailable, "The answer of Portainer is too large to read.")
)

// Source is one Portainer to read.
type Source struct {
	Name  string
	URL   string
	Token string
	// Fingerprint pins the certificate (SHA-256, lower case hex); empty
	// verifies it against the system CAs.
	Fingerprint string
}

// NewSource validates the address; the name defaults to the product. What is
// wrong with the rest is up to Problem, so that a saved connection with a
// faulty token is reported instead of left out.
func NewSource(name, rawURL, token, fingerprint string) (Source, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	// Credentials in the address would be stored and logged unencrypted.
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return Source{}, kernel.NewValidationError("url", "The address must look like https://portainer.example.lan:9443.")
	}
	// A pasted address of the web interface carries its page in the fragment.
	u.RawQuery, u.ForceQuery, u.Fragment, u.RawFragment = "", false, "", ""
	// Only the path loses the suffix: a host may be called "api".
	u.Path, u.RawPath = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/api"), ""
	return Source{Name: cmp.Or(strings.TrimSpace(name), "Portainer"), URL: u.String(), Token: strings.TrimSpace(token),
		Fingerprint: strings.ToLower(strings.ReplaceAll(strings.TrimSpace(fingerprint), ":", ""))}, nil
}

// Problem is why the Portainer must not be asked, or nil. It counts as
// refused, since the connection has to be changed.
func (s Source) Problem() error {
	var problem error
	switch fp, err := hex.DecodeString(s.Fingerprint); {
	case s.Token == "":
		problem = ErrTokenMissing
	case s.Fingerprint != "" && (err != nil || len(fp) != fingerprintBytes):
		problem = ErrInvalidFingerprint
	case s.Fingerprint != "" && !strings.HasPrefix(s.URL, "https://"):
		problem = ErrFingerprintNoTLS
	default:
		return nil
	}
	return fmt.Errorf("%w: %w", problem, kernel.ErrTargetAuth)
}
