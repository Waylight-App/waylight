// Package presenter maps the Portainer overview to JSON DTOs.
//
// Ring: Interface Adapters.
package presenter

import "waylight/internal/modules/portainer/domain"

// SourceDTO is one asked Portainer.
type SourceDTO struct {
	Name   string `json:"name"`
	Failed bool   `json:"failed"`
}

// ContainerDTO is a container of an environment.
type ContainerDTO struct {
	Name           string `json:"name"`
	State          string `json:"state"`
	Status         string `json:"status"`
	Health         string `json:"health" tstype:"'none' | 'healthy' | 'unhealthy' | 'starting'"`
	NeedsAttention bool   `json:"needsAttention"`
}

// EnvironmentDTO is an environment with its containers; countsOnly marks an
// edge environment without a container list.
type EnvironmentDTO struct {
	Source     string         `json:"source"`
	Name       string         `json:"name"`
	State      string         `json:"state" tstype:"'down' | 'unreadable' | 'ok' | 'nodata' | 'unsupported'"`
	CountsOnly bool           `json:"countsOnly"`
	Running    int            `json:"running"`
	Stopped    int            `json:"stopped"`
	Unhealthy  int            `json:"unhealthy"`
	Containers []ContainerDTO `json:"containers"`
}

// OverviewDTO is returned by GET /api/portainer/overview.
type OverviewDTO struct {
	Sources             []SourceDTO      `json:"sources"`
	Environments        []EnvironmentDTO `json:"environments"`
	OmittedEnvironments int              `json:"omittedEnvironments"`
}

// Overview maps the merged overview.
func Overview(o domain.Overview) OverviewDTO {
	dto := OverviewDTO{Sources: make([]SourceDTO, 0, len(o.Sources)),
		Environments: make([]EnvironmentDTO, 0, len(o.Environments)), OmittedEnvironments: o.Omitted}
	for _, s := range o.Sources {
		// The reason stays on the server; it may name internal hosts.
		dto.Sources = append(dto.Sources, SourceDTO{Name: s.Name, Failed: s.Err != nil})
	}
	for _, e := range o.Environments {
		env := EnvironmentDTO{Source: e.Source, Name: e.Name, State: string(e.State), CountsOnly: e.CountsOnly,
			Running: e.Counts.Running, Stopped: e.Counts.Stopped, Unhealthy: e.Counts.Unhealthy,
			Containers: make([]ContainerDTO, 0, len(e.Containers))}
		for _, c := range e.Containers {
			env.Containers = append(env.Containers, ContainerDTO{Name: c.Name, State: c.State, Status: c.Status,
				Health: string(c.Health()), NeedsAttention: c.NeedsAttention()})
		}
		dto.Environments = append(dto.Environments, env)
	}
	return dto
}
