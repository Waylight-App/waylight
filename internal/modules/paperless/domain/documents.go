package domain

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Limits of the module.
const (
	// MaxSources bounds the instances asked at once.
	MaxSources = 10
	// MaxListed bounds the listed inbox documents, newest first.
	MaxListed = 10
	// MaxFound bounds the search results per instance; the search field
	// shows no more.
	MaxFound = 5
	// MinQueryRunes keeps single letters from searching the whole archive.
	MinQueryRunes = 3
	// MaxQueryRunes bounds what is sent to Paperless-ngx.
	MaxQueryRunes = 200
)

// Document is one document of an instance.
type Document struct {
	Source string
	Title  string
	Added  time.Time
	// URL opens the document in Paperless-ngx.
	URL string
}

// Inbox is what one instance holds in its inbox.
type Inbox struct {
	// Count counts every document, listed or not.
	Count     int
	Documents []Document
}

// SourceStatus summarises one instance.
type SourceStatus struct {
	Name string
	// Err is why the instance could not be read, nil when it answered.
	Err error
}

// Overview merges the inboxes of all asked instances.
type Overview struct {
	Sources []SourceStatus
	// Documents lists at most MaxListed, the newest first.
	Documents []Document
	Count     int
}

// Merge combines what the sources reported; errs[i] is why source i did not
// answer.
func Merge(sources []Source, inboxes []Inbox, errs []error) Overview {
	var o Overview
	for i, s := range sources {
		o.Sources = append(o.Sources, SourceStatus{Name: s.Name, Err: errs[i]})
		o.Documents = append(o.Documents, inboxes[i].Documents...)
		o.Count += inboxes[i].Count
	}
	slices.SortStableFunc(o.Documents, func(a, b Document) int { return b.Added.Compare(a.Added) })
	o.Documents = o.Documents[:min(len(o.Documents), MaxListed)]
	return o
}

// Found is the answer to a search.
type Found struct {
	Documents []Document
	// Failed names the instances that did not answer.
	Failed []string
}

// Query cleans a search query; ok is false when it is too short to search.
func Query(raw string) (query string, ok bool) {
	query = strings.TrimSpace(raw)
	if utf8.RuneCountInString(query) > MaxQueryRunes {
		query = string([]rune(query)[:MaxQueryRunes])
	}
	return query, utf8.RuneCountInString(query) >= MinQueryRunes
}
