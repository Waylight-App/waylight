package domain

import (
	"cmp"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"waylight/internal/shared/kernel"
)

// Errors a person can act on.
var (
	ErrNotConfigured  = kernel.NewPublicError(kernel.ErrNotFound, "No Paperless-ngx connection is set up yet.")
	ErrRefused        = kernel.NewPublicError(kernel.ErrInvalid, "Paperless-ngx does not accept the API token. Check that it was copied completely and was not created again since.")
	ErrPermission     = kernel.NewPublicError(kernel.ErrInvalid, "The user of the API token may not view documents in Paperless-ngx.")
	ErrAccessDenied   = kernel.NewPublicError(kernel.ErrInvalid, "Access was denied before Paperless-ngx saw the token. Check what protects this address, such as a proxy in front of Paperless-ngx.")
	ErrNothingThere   = kernel.NewPublicError(kernel.ErrInvalid, "The API of Paperless-ngx is not at this address. Enter the address of its start page without anything after it.")
	ErrRejected       = kernel.NewPublicError(kernel.ErrInvalid, "The request was rejected. Check that Paperless-ngx allows this host name (PAPERLESS_URL), or try the https:// address.")
	ErrTooOld         = kernel.NewPublicError(kernel.ErrInvalid, "This Paperless-ngx does not offer API version 9. Update Paperless-ngx.")
	ErrNoTLS          = kernel.NewPublicError(kernel.ErrInvalid, "This address does not speak https. Try it with http://.")
	ErrRedirect       = kernel.NewPublicError(kernel.ErrInvalid, "This address redirects elsewhere. Enter the address Paperless-ngx is reached at.")
	ErrServer         = kernel.NewPublicError(kernel.ErrUnavailable, "Paperless-ngx answers with a server error. Try again later.")
	ErrBusy           = kernel.NewPublicError(kernel.ErrUnavailable, "Paperless-ngx refuses further requests for now. Try again later.")
	ErrUnreadable     = kernel.NewPublicError(kernel.ErrUnavailable, "Paperless-ngx could not be read.")
	ErrAnswerTooLarge = kernel.NewPublicError(kernel.ErrUnavailable, "The answer of Paperless-ngx is too large to read.")
)

// pageSuffix matches what a pasted address of a page or of the API has after
// the address of Paperless-ngx. A bare /documents stays: Paperless-ngx may be
// served under that path.
var pageSuffix = regexp.MustCompile(`/(dashboard|accounts/login|api(/documents)?|documents/\d+(/[a-z]+)?)$`)

// Source is one Paperless-ngx to read.
type Source struct {
	Name  string
	URL   string
	Token string
}

// NewSource validates a source; the name defaults to the product.
func NewSource(name, rawURL, token string) (Source, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	// Credentials in the address would be stored and logged unencrypted.
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return Source{}, kernel.NewValidationError("url", "The address must look like http://paperless.example.lan:8000.")
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return Source{}, kernel.NewValidationError("token", "The API token is required.")
	}
	u.RawQuery, u.ForceQuery, u.Fragment, u.RawFragment = "", false, "", ""
	// Only the path loses a suffix: a host may be called "api".
	u.Path, u.RawPath = pageSuffix.ReplaceAllString(strings.TrimRight(u.Path, "/"), ""), ""
	return Source{Name: cmp.Or(strings.TrimSpace(name), "Paperless-ngx"), URL: u.String(), Token: token}, nil
}

// DocumentURL is the page of a document in the web interface.
func (s Source) DocumentURL(id int) string {
	return s.URL + "/documents/" + strconv.Itoa(id) + "/details"
}
