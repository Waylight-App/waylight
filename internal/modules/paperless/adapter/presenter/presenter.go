// Package presenter maps the documents of Paperless-ngx to JSON DTOs.
//
// Ring: Interface Adapters.
package presenter

import (
	"time"

	"waylight/internal/modules/paperless/domain"
)

// SourceDTO is one asked instance.
type SourceDTO struct {
	Name   string `json:"name"`
	Failed bool   `json:"failed"`
}

// DocumentDTO is one document.
type DocumentDTO struct {
	Source string `json:"source"`
	Title  string `json:"title"`
	// Added is empty when the instance did not say.
	Added string `json:"added"`
	URL   string `json:"url"`
}

// InboxDTO is returned by GET /api/paperless/inbox.
type InboxDTO struct {
	Sources   []SourceDTO   `json:"sources"`
	Documents []DocumentDTO `json:"documents"`
	Count     int           `json:"count"`
}

// FoundDTO is returned by GET /api/paperless/search.
type FoundDTO struct {
	Documents []DocumentDTO `json:"documents"`
	Failed    []string      `json:"failed"`
}

// Inbox maps the merged inbox.
func Inbox(o domain.Overview) InboxDTO {
	dto := InboxDTO{Sources: make([]SourceDTO, 0, len(o.Sources)), Documents: documents(o.Documents), Count: o.Count}
	for _, s := range o.Sources {
		// The reason stays on the server; it may name internal hosts.
		dto.Sources = append(dto.Sources, SourceDTO{Name: s.Name, Failed: s.Err != nil})
	}
	return dto
}

// Found maps the answer to a search.
func Found(f domain.Found) FoundDTO {
	return FoundDTO{Documents: documents(f.Documents), Failed: append([]string{}, f.Failed...)}
}

func documents(list []domain.Document) []DocumentDTO {
	out := make([]DocumentDTO, 0, len(list))
	for _, d := range list {
		added := ""
		if !d.Added.IsZero() {
			added = d.Added.Format(time.RFC3339)
		}
		out = append(out, DocumentDTO{Source: d.Source, Title: d.Title, Added: added, URL: d.URL})
	}
	return out
}
