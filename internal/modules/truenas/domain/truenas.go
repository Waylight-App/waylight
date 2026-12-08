package domain

import (
	"cmp"
	"encoding/hex"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"waylight/internal/shared/kernel"
)

// Limits of the module.
const (
	// MaxSources bounds the systems one widget asks.
	MaxSources = 10
	// MaxPools and MaxAlerts bound what is listed; a tile cannot show more.
	MaxPools  = 20
	MaxAlerts = 20
)

// fingerprintBytes is the length of a SHA-256 certificate fingerprint.
const fingerprintBytes = 32

// Errors a person can act on.
var (
	ErrNotConfigured = kernel.NewPublicError(kernel.ErrNotFound, "No TrueNAS connection is set up yet.")
	ErrRefused       = kernel.NewPublicError(kernel.ErrInvalid, "TrueNAS does not accept the API key. Check the user name and the key; a revoked or expired key has to be renewed in TrueNAS.")
	ErrPermission    = kernel.NewPublicError(kernel.ErrInvalid, "The TrueNAS account may not read pools and alerts. Give it the read-only administrator role.")
	ErrSignInMissing = kernel.NewPublicError(kernel.ErrInvalid, "TrueNAS needs the user name of the API key and the key.")
	// ErrNeedsHTTPS keeps the key off plain HTTP, where TrueNAS revokes it.
	ErrNeedsHTTPS         = kernel.NewPublicError(kernel.ErrInvalid, "The address must start with https://. TrueNAS revokes API keys that are sent without encryption.")
	ErrInvalidFingerprint = kernel.NewPublicError(kernel.ErrInvalid, "The certificate fingerprint has to be a SHA-256 value of 64 hexadecimal characters.")
	ErrCertificate        = kernel.NewPublicError(kernel.ErrInvalid, "The certificate of TrueNAS is not trusted. Check the SHA-256 fingerprint, or give TrueNAS a certificate this server trusts.")
	ErrAccessDenied       = kernel.NewPublicError(kernel.ErrInvalid, "Access was denied before the sign-in. Check what protects this address, such as a proxy in front of TrueNAS.")
	ErrNoTLS              = kernel.NewPublicError(kernel.ErrInvalid, "This address does not speak https, which TrueNAS needs. Check the port.")
	ErrNoAPI              = kernel.NewPublicError(kernel.ErrInvalid, "No TrueNAS API was found at this address. TrueNAS 25.04 or newer is needed.")
	ErrStandby            = kernel.NewPublicError(kernel.ErrInvalid, "This is the standby node of a high-availability system. Use the shared address.")
	ErrServer             = kernel.NewPublicError(kernel.ErrUnavailable, "TrueNAS answers with a server error. Try again later.")
	ErrBusy               = kernel.NewPublicError(kernel.ErrUnavailable, "TrueNAS refuses further requests for now. Try again later.")
	ErrClosed             = kernel.NewPublicError(kernel.ErrUnavailable, "TrueNAS closed the connection. Check that it allows the address of this server.")
	ErrUnreadable         = kernel.NewPublicError(kernel.ErrUnavailable, "TrueNAS could not be read.")
	ErrAnswerTooLarge     = kernel.NewPublicError(kernel.ErrUnavailable, "The answer of TrueNAS is too large to read.")
)

// Source is one TrueNAS system to read.
type Source struct {
	Name string
	URL  string
	// Username owns the API key; TrueNAS asks for both.
	Username string
	APIKey   string
	// Fingerprint pins the certificate (SHA-256, lower case hex); empty
	// verifies it against the system CAs.
	Fingerprint string
}

// NewSource validates the address; the name defaults to the product. What is
// wrong with the rest is up to Problem, so that a saved connection with a
// faulty sign-in is reported instead of left out.
func NewSource(name, rawURL, username, apiKey, fingerprint string) (Source, error) {
	rawURL = strings.TrimSpace(rawURL)
	u, err := url.Parse(rawURL)
	if err == nil {
		// A pasted address of the web interface leads to the system behind it.
		if i := strings.Index(u.Path+"/", "/ui/"); i >= 0 {
			u.Path, u.RawPath, u.RawQuery, u.Fragment, u.ForceQuery = u.Path[:i], "", "", "", false
			rawURL = u.String()
		}
	}
	rawURL = strings.TrimRight(rawURL, "/")
	// Credentials in the address would be stored and logged unencrypted.
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Source{}, kernel.NewValidationError("url", "The address must look like https://nas.example.lan.")
	}
	return Source{Name: cmp.Or(strings.TrimSpace(name), "TrueNAS"), URL: rawURL,
		Username: strings.TrimSpace(username), APIKey: strings.TrimSpace(apiKey),
		Fingerprint: strings.ToLower(strings.ReplaceAll(strings.TrimSpace(fingerprint), ":", ""))}, nil
}

// Problem is why the system must not be asked, or nil. It counts as refused,
// since the connection has to be changed.
func (s Source) Problem() error {
	var problem error
	switch fp, err := hex.DecodeString(s.Fingerprint); {
	case !strings.HasPrefix(strings.ToLower(s.URL), "https://"):
		problem = ErrNeedsHTTPS
	case s.Username == "" || s.APIKey == "":
		problem = ErrSignInMissing
	case s.Fingerprint != "" && (err != nil || len(fp) != fingerprintBytes):
		problem = ErrInvalidFingerprint
	default:
		return nil
	}
	return fmt.Errorf("%w: %w", problem, kernel.ErrTargetAuth)
}

// State is how a pool is doing.
type State string

// States, in the order pools are listed.
const (
	StateError   State = "error"
	StateWarning State = "warning"
	StateOK      State = "ok"
)

var stateOrder = []State{StateError, StateWarning, StateOK}

// statusOnline is the ZFS status of a pool with all its parts present.
const statusOnline = "ONLINE"

// Pool is a storage pool.
type Pool struct {
	Source string
	Name   string
	// Status is the ZFS status, such as ONLINE or DEGRADED.
	Status string
	State  State
	// Size and Used are raw bytes as ZFS counts them; Size is 0 when TrueNAS
	// does not know it.
	Size int64
	Used int64
}

// PoolState judges a pool from what TrueNAS says about it.
func PoolState(status string, healthy, warning bool) State {
	switch {
	case status != statusOnline || !healthy:
		return StateError
	case warning:
		return StateWarning
	}
	return StateOK
}

// Severity is how serious an alert is.
type Severity string

// Severities, in the order alerts are listed.
const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

var severityOrder = []Severity{SeverityError, SeverityWarning, SeverityInfo}

// SeverityOf maps the alert levels of TrueNAS. A level not known yet counts
// as a warning, so that it is not overlooked.
func SeverityOf(level string) Severity {
	switch level {
	case "INFO", "NOTICE":
		return SeverityInfo
	case "ERROR", "CRITICAL", "ALERT", "EMERGENCY":
		return SeverityError
	}
	return SeverityWarning
}

// Alert is an active alert.
type Alert struct {
	Source   string
	Severity Severity
	Text     string
}

// Snapshot is what one system reports.
type Snapshot struct {
	Pools  []Pool
	Alerts []Alert
}

// SourceStatus summarises one system.
type SourceStatus struct {
	Name string
	// Err is why the system could not be read, nil when it answered.
	Err error
}

// Overview merges what all asked systems report.
type Overview struct {
	Sources []SourceStatus
	// Pools lists at most MaxPools, troubled ones first.
	Pools []Pool
	// PoolTotal and Troubled count every pool, listed or not.
	PoolTotal int
	Troubled  int
	// Alerts lists at most MaxAlerts, the most serious first.
	Alerts []Alert
	// AlertTotal and Urgent count every alert; Urgent leaves out notices.
	AlertTotal int
	Urgent     int
}

// Merge combines the snapshots in source order; errs[i] is why source i did
// not answer. The snapshots are not changed.
func Merge(sources []Source, snaps []Snapshot, errs []error) Overview {
	var o Overview
	for i, s := range sources {
		o.Sources = append(o.Sources, SourceStatus{Name: s.Name, Err: errs[i]})
		o.Pools = append(o.Pools, snaps[i].Pools...)
		o.Alerts = append(o.Alerts, snaps[i].Alerts...)
	}
	slices.SortStableFunc(o.Pools, func(a, b Pool) int {
		return cmp.Compare(slices.Index(stateOrder, a.State), slices.Index(stateOrder, b.State))
	})
	slices.SortStableFunc(o.Alerts, func(a, b Alert) int {
		return cmp.Compare(slices.Index(severityOrder, a.Severity), slices.Index(severityOrder, b.Severity))
	})
	for _, p := range o.Pools {
		if p.State != StateOK {
			o.Troubled++
		}
	}
	for _, a := range o.Alerts {
		if a.Severity != SeverityInfo {
			o.Urgent++
		}
	}
	o.PoolTotal, o.AlertTotal = len(o.Pools), len(o.Alerts)
	o.Pools = o.Pools[:min(o.PoolTotal, MaxPools)]
	o.Alerts = o.Alerts[:min(o.AlertTotal, MaxAlerts)]
	return o
}
