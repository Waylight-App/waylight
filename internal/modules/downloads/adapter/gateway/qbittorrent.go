package gateway

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"waylight/internal/modules/downloads/domain"
	"waylight/internal/shared/kernel"
)

// unknownETA is the value qBittorrent sends while it cannot estimate.
const unknownETA = 8640000

// QBittorrent reads the WebUI API v2 of qBittorrent 4.1 and newer. It
// signs in for each read and signs out again, so no session is kept.
type QBittorrent struct{ http *http.Client }

// NewQBittorrent returns the client.
func NewQBittorrent(client *http.Client) *QBittorrent { return &QBittorrent{http: client} }

type torrent struct {
	Name     string  `json:"name"`
	State    string  `json:"state"`
	Progress float64 `json:"progress"`
	Size     int64   `json:"size"`
	Speed    int64   `json:"dlspeed"`
	ETA      int64   `json:"eta"`
}

// Snapshot implements usecase.Client.
func (q *QBittorrent) Snapshot(ctx context.Context, s domain.Source) (domain.Snapshot, error) {
	session, err := q.login(ctx, s)
	if err != nil {
		return domain.Snapshot{}, err
	}
	defer q.logout(ctx, s, session)

	// The filter exists in 4.x and 5.x and leaves finished torrents out.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+"/api/v2/torrents/info?filter=downloading", nil)
	if err != nil {
		return domain.Snapshot{}, fmt.Errorf("build request: %w", err)
	}
	for _, c := range session {
		req.AddCookie(c)
	}
	res, err := q.http.Do(req)
	if err != nil {
		return domain.Snapshot{}, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return domain.Snapshot{}, statusError(res)
	}
	var torrents []torrent
	if err := decode(res, &torrents, maxTorrentBytes); err != nil {
		return domain.Snapshot{}, err
	}
	var snap domain.Snapshot
	for _, t := range torrents {
		d := domain.Download{Source: s.Name, Name: t.Name, State: torrentState(t.State),
			Progress: t.Progress * 100, Size: t.Size, Speed: t.Speed}
		if d.State == domain.StateDownloading && t.ETA < unknownETA {
			d.TimeLeft = time.Duration(t.ETA) * time.Second
		}
		snap.Speed += t.Speed
		snap.Downloads = append(snap.Downloads, d)
	}
	return snap, nil
}

// login returns the session cookies; their name differs between versions,
// so all of them are sent back. Versions before 5.2 answer 200 with "Ok."
// or "Fails.", newer ones 204 or 401.
func (q *QBittorrent) login(ctx context.Context, s domain.Source) ([]*http.Cookie, error) {
	res, err := postForm(ctx, q.http, s.URL+"/api/v2/auth/login",
		url.Values{"username": {s.Username}, "password": {s.Secret}})
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusNoContent:
	case http.StatusOK:
		switch reply(res) {
		case "Ok.":
		case "Fails.":
			return nil, fmt.Errorf("%w: login refused", kernel.ErrTargetAuth)
		default:
			return nil, fmt.Errorf("%w: unexpected login answer", kernel.ErrTargetWrongService)
		}
	case http.StatusForbidden:
		// Retrying would only prolong the ban, so it counts as refused.
		return nil, fmt.Errorf("%w: %w", domain.ErrBanned, kernel.ErrTargetAuth)
	default:
		return nil, statusError(res)
	}
	return res.Cookies(), nil
}

// logout ends the session; a failure only leaves it to expire.
func (q *QBittorrent) logout(ctx context.Context, s domain.Source, session []*http.Cookie) {
	if res, err := postForm(ctx, q.http, s.URL+"/api/v2/auth/logout", nil, session...); err == nil {
		_ = res.Body.Close()
	}
}

// torrentState maps qBittorrent's states; 5.x renamed pausedDL to
// stoppedDL.
func torrentState(state string) domain.State {
	switch state {
	case "downloading", "forcedDL":
		return domain.StateDownloading
	case "metaDL", "forcedMetaDL", "checkingDL", "checkingResumeData", "allocating", "moving":
		return domain.StateChecking
	case "stalledDL":
		return domain.StateStalled
	case "pausedDL", "stoppedDL":
		return domain.StatePaused
	}
	return domain.StateQueued
}
