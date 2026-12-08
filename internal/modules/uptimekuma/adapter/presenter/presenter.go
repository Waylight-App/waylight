// Package presenter maps the monitors of Uptime Kuma to JSON DTOs.
//
// Ring: Interface Adapters.
package presenter

import "waylight/internal/modules/uptimekuma/domain"

// SourceDTO is one asked instance.
type SourceDTO struct {
	Name   string `json:"name"`
	Failed bool   `json:"failed"`
}

// MonitorDTO is one monitor.
type MonitorDTO struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	State  string `json:"state" tstype:"'down' | 'pending' | 'maintenance' | 'up'"`
}

// MonitorsDTO is returned by GET /api/uptimekuma/monitors.
type MonitorsDTO struct {
	Sources  []SourceDTO  `json:"sources"`
	Monitors []MonitorDTO `json:"monitors"`
	Total    int          `json:"total"`
	Down     int          `json:"down"`
}

// Monitors maps the merged overview.
func Monitors(o domain.Overview) MonitorsDTO {
	dto := MonitorsDTO{Sources: make([]SourceDTO, 0, len(o.Sources)), Monitors: make([]MonitorDTO, 0, len(o.Monitors)), Total: o.Total, Down: o.Down}
	for _, s := range o.Sources {
		// The reason stays on the server; it may name internal hosts.
		dto.Sources = append(dto.Sources, SourceDTO{Name: s.Name, Failed: s.Err != nil})
	}
	for _, m := range o.Monitors {
		dto.Monitors = append(dto.Monitors, MonitorDTO{Source: m.Source, Name: m.Name, State: string(m.State)})
	}
	return dto
}
