// Package presenter maps the reverse proxy overview to JSON DTOs.
//
// Ring: Interface Adapters.
package presenter

import "waylight/internal/modules/reverseproxy/domain"

// SourceDTO is one asked proxy.
type SourceDTO struct {
	Name   string `json:"name"`
	Failed bool   `json:"failed"`
	// NoCertificates means the proxy does not tell about certificates.
	NoCertificates bool `json:"noCertificates"`
}

// HostDTO is a proxy host or router.
type HostDTO struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	State  string `json:"state" tstype:"'error' | 'warning' | 'ok' | 'disabled'"`
}

// CertificateDTO is a certificate; days left is negative or 0 once expired.
type CertificateDTO struct {
	Source   string `json:"source"`
	Name     string `json:"name"`
	Validity string `json:"validity" tstype:"'valid' | 'expiring' | 'expired'"`
	DaysLeft int    `json:"daysLeft"`
}

// OverviewDTO is returned by GET /api/reverseproxy/overview.
type OverviewDTO struct {
	Sources      []SourceDTO      `json:"sources"`
	Hosts        []HostDTO        `json:"hosts"`
	Total        int              `json:"total"`
	Errors       int              `json:"errors"`
	Certificates []CertificateDTO `json:"certificates"`
	Expiring     int              `json:"expiring"`
}

// Overview maps the merged overview.
func Overview(o domain.Overview) OverviewDTO {
	dto := OverviewDTO{
		Sources: make([]SourceDTO, 0, len(o.Sources)), Hosts: make([]HostDTO, 0, len(o.Hosts)), Total: o.Total, Errors: o.Errors,
		Certificates: make([]CertificateDTO, 0, len(o.Certificates)), Expiring: o.Expiring,
	}
	for _, s := range o.Sources {
		// The reason stays on the server; it may name internal hosts.
		dto.Sources = append(dto.Sources, SourceDTO{Name: s.Name, Failed: s.Err != nil, NoCertificates: s.NoCertificates})
	}
	for _, h := range o.Hosts {
		dto.Hosts = append(dto.Hosts, HostDTO{Source: h.Source, Name: h.Name, State: string(h.State)})
	}
	for _, c := range o.Certificates {
		dto.Certificates = append(dto.Certificates, CertificateDTO{Source: c.Source, Name: c.Name, Validity: string(c.Validity), DaysLeft: c.DaysLeft})
	}
	return dto
}
