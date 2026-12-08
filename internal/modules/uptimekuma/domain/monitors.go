package domain

import (
	"cmp"
	"net/url"
	"slices"
	"strings"

	"waylight/internal/shared/kernel"
)

// Limits of the module.
const (
	// MaxSources bounds the instances one widget asks.
	MaxSources = 10
	// MaxListed bounds the listed monitors; a tile cannot show more.
	MaxListed = 50
)

// ErrNotConfigured is returned while there is no usable connection.
var ErrNotConfigured = kernel.NewPublicError(kernel.ErrNotFound, "No Uptime Kuma connection is set up yet.")

// ErrKeyRefused covers a wrong key and Uptime Kuma's rate limit, which it
// answers the same way.
var ErrKeyRefused = kernel.NewPublicError(kernel.ErrInvalid, "Uptime Kuma does not accept the API key.")

// ErrAnswerTooLarge means the metrics exceed what is read.
var ErrAnswerTooLarge = kernel.NewPublicError(kernel.ErrUnavailable, "The metrics of Uptime Kuma are too large to read.")

// Source is one Uptime Kuma instance to read.
type Source struct {
	Name   string
	URL    string
	APIKey string
}

// NewSource validates a source; the name defaults to the product.
func NewSource(name, rawURL, apiKey string) (Source, error) {
	rawURL = strings.TrimRight(strings.TrimSpace(rawURL), "/")
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Source{}, kernel.NewValidationError("url", "The address must look like http://status.example.lan:3001.")
	}
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return Source{}, kernel.NewValidationError("apiKey", "The API key is required.")
	}
	return Source{Name: cmp.Or(strings.TrimSpace(name), "Uptime Kuma"), URL: rawURL, APIKey: apiKey}, nil
}

// State is how a monitor is doing.
type State string

// States, in the order monitors are listed.
const (
	StateDown State = "down"
	// StatePending is a failed check that is still being retried.
	StatePending     State = "pending"
	StateMaintenance State = "maintenance"
	StateUp          State = "up"
)

var stateOrder = []State{StateDown, StatePending, StateMaintenance, StateUp}

// Monitor is one monitor of an instance.
type Monitor struct {
	Source string
	Name   string
	State  State
}

// SourceStatus summarises one instance.
type SourceStatus struct {
	Name string
	// Err is why the instance could not be read, nil when it answered.
	Err error
}

// Overview merges the monitors of all asked instances.
type Overview struct {
	Sources []SourceStatus
	// Monitors lists at most MaxListed, the ones that are down first.
	Monitors []Monitor
	// Total and Down count every monitor, listed or not.
	Total int
	Down  int
}

// Merge combines what the sources reported; errs[i] is why source i did not
// answer.
func Merge(sources []Source, monitors [][]Monitor, errs []error) Overview {
	var o Overview
	for i, s := range sources {
		o.Sources = append(o.Sources, SourceStatus{Name: s.Name, Err: errs[i]})
		o.Monitors = append(o.Monitors, monitors[i]...)
	}
	slices.SortStableFunc(o.Monitors, func(a, b Monitor) int {
		return cmp.Or(
			cmp.Compare(slices.Index(stateOrder, a.State), slices.Index(stateOrder, b.State)),
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
		)
	})
	o.Total = len(o.Monitors)
	for _, m := range o.Monitors {
		if m.State == StateDown {
			o.Down++
		}
	}
	o.Monitors = o.Monitors[:min(o.Total, MaxListed)]
	return o
}
