// Package presenter maps download queue results to JSON DTOs.
//
// Ring: Interface Adapters.
package presenter

import (
	"math"

	"waylight/internal/modules/downloads/domain"
)

// SourceDTO is one asked client.
type SourceDTO struct {
	Name   string `json:"name"`
	Speed  int64  `json:"speed"`
	Failed bool   `json:"failed"`
}

// DownloadDTO is one entry of a queue; speed and time left are 0 when
// unknown.
type DownloadDTO struct {
	Source          string  `json:"source"`
	Name            string  `json:"name"`
	State           string  `json:"state" tstype:"'downloading' | 'checking' | 'stalled' | 'queued' | 'paused'"`
	Progress        float64 `json:"progress"`
	Size            int64   `json:"size"`
	Speed           int64   `json:"speed"`
	TimeLeftSeconds int64   `json:"timeLeftSeconds"`
}

// QueueDTO is returned by GET /api/downloads/queue.
type QueueDTO struct {
	Sources   []SourceDTO   `json:"sources"`
	Downloads []DownloadDTO `json:"downloads"`
	Total     int           `json:"total"`
}

// Queue maps the merged overview.
func Queue(o domain.Overview) QueueDTO {
	dto := QueueDTO{Sources: make([]SourceDTO, 0, len(o.Sources)), Downloads: make([]DownloadDTO, 0, len(o.Downloads)), Total: o.Total}
	for _, s := range o.Sources {
		// The reason stays on the server; it may name internal hosts.
		dto.Sources = append(dto.Sources, SourceDTO{Name: s.Name, Speed: s.Speed, Failed: s.Err != nil})
	}
	for _, d := range o.Downloads {
		// Rounded down, so a download never shows 100 % before it is done.
		dto.Downloads = append(dto.Downloads, DownloadDTO{Source: d.Source, Name: d.Name, State: string(d.State),
			Progress: math.Floor(d.Progress), Size: d.Size, Speed: d.Speed, TimeLeftSeconds: int64(d.TimeLeft.Seconds())})
	}
	return dto
}
