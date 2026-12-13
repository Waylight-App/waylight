package usecase

import (
	"time"

	"waylight/internal/modules/services/domain"
	"waylight/internal/shared/kernel"
)

// CompactState sums the services up for the compact view (#594, #597):
// "11 of 12 running", with the service that is down (or the number of
// them) as detail. Tiles that lost their container and example tiles of
// the sample data (#854) are left out; with only example tiles the summary
// says so instead of claiming there are none. Services not checked yet count
// as neither up nor down.
func CompactState(list []ServiceView, now time.Time) kernel.CompactState {
	total, online, offline, examples := 0, 0, 0, 0
	var down string
	var lastOnline time.Time
	for _, s := range list {
		if s.Example && !s.Hidden {
			examples++
		}
		if s.Hidden || s.Example {
			continue
		}
		total++
		switch domain.State(s.State) {
		case domain.StateOnline:
			online++
		case domain.StateOffline:
			offline++
			if down == "" {
				down, lastOnline = s.Name, s.LastOnlineAt
			}
		}
	}
	state := kernel.CompactState{Level: kernel.CompactNone, Count: kernel.IntPtr(offline), UpdatedAt: now}
	switch {
	case total == 0 && examples > 0:
		state.Title = kernel.NewText("Example services only")
		state.Empty = true
		return state
	case total == 0:
		state.Title = kernel.NewText("No services yet")
		state.Empty = true
		return state
	case offline == 0 && online == total:
		state.Level = kernel.CompactOK
	case offline > 0:
		state.Level = kernel.CompactProblem
	}
	state.Title = kernel.NewTextf("{online} of {total} running", "online", online, "total", total)
	switch {
	case offline == 1:
		state.Detail = kernel.NewTextf("{name} is down", "name", down)
		// With several services down one time would be ambiguous.
		state.LastOKAt = lastOnline
	case offline > 1:
		state.Detail = kernel.NewTextf("{count} services down", "count", offline)
	}
	return state
}
