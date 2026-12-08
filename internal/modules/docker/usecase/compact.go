package usecase

import "waylight/internal/shared/kernel"

// CompactState sums the container list up for the compact view (#638):
// how many run, and what needs a look. Containers stopped on purpose do not
// colour it; unhealthy and failed ones and an unreachable Docker API do.
func CompactState(res ListResponse) kernel.CompactState {
	state := kernel.CompactState{
		Title:     kernel.NewTextf("{running} of {total} running", "running", res.Running, "total", res.Total),
		Level:     kernel.CompactNone,
		Count:     kernel.IntPtr(res.Unhealthy + res.Failed),
		UpdatedAt: res.UpdatedAt,
	}
	switch {
	case res.Error != "":
		state.Level = kernel.CompactAttention
		state.Detail = kernel.NewText("Docker is not reachable")
	case res.Failed > 0:
		state.Level = kernel.CompactAttention
		state.Detail = kernel.NewTextf("Need attention: {count}", "count", res.Unhealthy+res.Failed)
	case res.Unhealthy > 0:
		state.Level = kernel.CompactAttention
		state.Detail = kernel.NewTextf("{count} unhealthy", "count", res.Unhealthy)
	case res.Stopped > 0:
		state.Detail = kernel.NewTextf("{count} stopped", "count", res.Stopped)
	case res.Total == 0:
		state.Empty = true
	}
	return state
}
