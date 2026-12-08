// Package presenter maps the TrueNAS overview to JSON DTOs.
//
// Ring: Interface Adapters.
package presenter

import "waylight/internal/modules/truenas/domain"

// SourceDTO is one asked system.
type SourceDTO struct {
	Name   string `json:"name"`
	Failed bool   `json:"failed"`
}

// PoolDTO is a storage pool; size is 0 when unknown.
type PoolDTO struct {
	Source    string `json:"source"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	State     string `json:"state" tstype:"'error' | 'warning' | 'ok'"`
	SizeBytes int64  `json:"sizeBytes"`
	UsedBytes int64  `json:"usedBytes"`
}

// AlertDTO is an active alert in the words of TrueNAS.
type AlertDTO struct {
	Source   string `json:"source"`
	Severity string `json:"severity" tstype:"'error' | 'warning' | 'info'"`
	Text     string `json:"text"`
}

// OverviewDTO is returned by GET /api/truenas/overview.
type OverviewDTO struct {
	Sources    []SourceDTO `json:"sources"`
	Pools      []PoolDTO   `json:"pools"`
	PoolTotal  int         `json:"poolTotal"`
	Troubled   int         `json:"troubled"`
	Alerts     []AlertDTO  `json:"alerts"`
	AlertTotal int         `json:"alertTotal"`
}

// Overview maps the merged overview.
func Overview(o domain.Overview) OverviewDTO {
	dto := OverviewDTO{
		Sources: make([]SourceDTO, 0, len(o.Sources)), Pools: make([]PoolDTO, 0, len(o.Pools)), PoolTotal: o.PoolTotal,
		Troubled: o.Troubled, Alerts: make([]AlertDTO, 0, len(o.Alerts)), AlertTotal: o.AlertTotal,
	}
	for _, s := range o.Sources {
		// The reason stays on the server; it may name internal hosts.
		dto.Sources = append(dto.Sources, SourceDTO{Name: s.Name, Failed: s.Err != nil})
	}
	for _, p := range o.Pools {
		dto.Pools = append(dto.Pools, PoolDTO{Source: p.Source, Name: p.Name, Status: p.Status, State: string(p.State),
			SizeBytes: p.Size, UsedBytes: p.Used})
	}
	for _, a := range o.Alerts {
		dto.Alerts = append(dto.Alerts, AlertDTO{Source: a.Source, Severity: string(a.Severity), Text: a.Text})
	}
	return dto
}
