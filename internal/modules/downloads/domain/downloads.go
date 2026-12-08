package domain

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
	"time"

	"waylight/internal/shared/kernel"
)

// Client is a supported download client.
type Client string

// Supported clients.
const (
	ClientQBittorrent Client = "qbittorrent"
	ClientSABnzbd     Client = "sabnzbd"
)

// Clients lists every supported client.
func Clients() []Client { return []Client{ClientQBittorrent, ClientSABnzbd} }

// Title is the product name in its own spelling.
func (c Client) Title() string {
	switch c {
	case ClientQBittorrent:
		return "qBittorrent"
	case ClientSABnzbd:
		return "SABnzbd"
	}
	return string(c)
}

// Limits of the module.
const (
	// MaxSources bounds the clients one widget asks.
	MaxSources = 10
	// MaxDownloads bounds the listed downloads; a tile cannot show more.
	MaxDownloads = 20
)

// ErrNotConfigured is returned while there is no usable connection.
var ErrNotConfigured = kernel.NewPublicError(kernel.ErrNotFound, "No qBittorrent or SABnzbd connection is set up yet.")

// ErrLoginRefused means qBittorrent does not accept the account.
var ErrLoginRefused = kernel.NewPublicError(kernel.ErrInvalid, "qBittorrent does not accept the user name and password.")

// ErrBanned means qBittorrent locked this server out for a while.
var ErrBanned = kernel.NewPublicError(kernel.ErrInvalid, "qBittorrent has blocked this server after too many failed sign-ins. Wait or restart qBittorrent.")

// ErrHostRefused is SABnzbd's protection against unknown host names.
var ErrHostRefused = kernel.NewPublicError(kernel.ErrInvalid, "SABnzbd refuses this host name. Add it to the host whitelist in SABnzbd or use the IP address.")

// ErrQueueTooLarge means a client's answer exceeds what is read.
var ErrQueueTooLarge = kernel.NewPublicError(kernel.ErrUnavailable, "The download queue is too large to read.")

// Source is one client to read.
type Source struct {
	Client Client
	Name   string
	URL    string
	// Username is the qBittorrent account; SABnzbd has none.
	Username string
	// Secret is the qBittorrent password or the SABnzbd API key.
	Secret string
}

// NewSource validates a source; the name defaults to the product.
func NewSource(client Client, name, rawURL, username, secret string) (Source, error) {
	if !slices.Contains(Clients(), client) {
		return Source{}, kernel.NewValidationError("client", "Choose qBittorrent or SABnzbd.")
	}
	rawURL = strings.TrimRight(strings.TrimSpace(rawURL), "/")
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Source{}, kernel.NewValidationError("url", "The address must look like http://downloads.example.lan:8080.")
	}
	if secret == "" {
		return Source{}, kernel.NewValidationError("secret", "The password or API key is required.")
	}
	username = strings.TrimSpace(username)
	if client == ClientQBittorrent && username == "" {
		return Source{}, kernel.NewValidationError("username", "qBittorrent needs a user name.")
	}
	return Source{Client: client, Name: cmp.Or(strings.TrimSpace(name), client.Title()), URL: rawURL, Username: username, Secret: secret}, nil
}

// State is what a download is doing.
type State string

// States, in the order downloads are listed.
const (
	StateDownloading State = "downloading"
	// StateChecking covers work before or between transfers, such as
	// fetching metadata or checking files.
	StateChecking State = "checking"
	StateStalled  State = "stalled"
	StateQueued   State = "queued"
	StatePaused   State = "paused"
)

var stateOrder = []State{StateDownloading, StateChecking, StateStalled, StateQueued, StatePaused}

// Download is one entry of a queue.
type Download struct {
	Source string
	Name   string
	State  State
	// Progress is between 0 and 100.
	Progress float64
	Size     int64
	// Speed is in bytes per second; 0 when the client reports none per
	// download.
	Speed int64
	// TimeLeft is 0 when unknown.
	TimeLeft time.Duration
}

// Snapshot is what one client reports.
type Snapshot struct {
	Downloads []Download
	// Speed is the client's total download speed in bytes per second.
	Speed int64
}

// SourceStatus summarises one client.
type SourceStatus struct {
	Client Client
	Name   string
	Speed  int64
	// Err is why the client could not be read, nil when it answered.
	Err error
}

// Overview merges the queues of all asked clients.
type Overview struct {
	Sources   []SourceStatus
	Downloads []Download
	// Total counts every download, including those beyond MaxDownloads.
	Total int
}

// Merge combines the snapshots in source order and lists active downloads
// first; errs[i] is why source i did not answer.
func Merge(sources []Source, snaps []Snapshot, errs []error) Overview {
	var o Overview
	for i, s := range sources {
		o.Sources = append(o.Sources, SourceStatus{Client: s.Client, Name: s.Name, Speed: snaps[i].Speed, Err: errs[i]})
		o.Downloads = append(o.Downloads, snaps[i].Downloads...)
	}
	slices.SortStableFunc(o.Downloads, func(a, b Download) int {
		return cmp.Compare(slices.Index(stateOrder, a.State), slices.Index(stateOrder, b.State))
	})
	o.Total = len(o.Downloads)
	o.Downloads = o.Downloads[:min(o.Total, MaxDownloads)]
	return o
}
