package usecase

import (
	"time"

	"waylight/internal/modules/bookmarks/domain"
)

// Filter narrows ListBookmarks. Empty fields match everything; FolderID
// "none" selects unfiled bookmarks.
type Filter struct {
	FolderID string
	Tag      string
	Query    string
	// Broken keeps only bookmarks whose last link check failed (#72).
	Broken bool
	// Duplicates keeps only the viewer's bookmarks that store an address
	// more than once (#991).
	Duplicates bool
}

// UnfiledFolderID selects bookmarks without folder in a Filter.
const UnfiledFolderID = "none"

// Input carries the editable fields of a bookmark.
type Input struct {
	FolderID    string
	Title       string
	URL         string
	Description string
	Tags        []string
}

// BookmarkView is a bookmark at the use case boundary.
type BookmarkView struct {
	ID, FolderID, Title, URL, Description string
	Tags                                  []string
	CreatedAt                             time.Time
	// Link is the result of the last link check (#72).
	Link domain.LinkStatus
	// HasIcon reports whether a favicon is stored.
	HasIcon bool
	// DuplicateGroup is the address shared with another bookmark of the
	// viewer, "" for a bookmark without duplicate; set by ListBookmarks.
	DuplicateGroup string
	// Visibility and Mine tell whether the bookmark is shared and whether
	// the viewer may change it (ADR 0018, #298).
	Visibility string
	Mine       bool
}

// SettingsView are the outbound features of the module (#72).
type SettingsView struct {
	Enrich     bool
	CheckLinks bool
}

// FolderView is a folder with the number of bookmarks it contains.
type FolderView struct {
	ID       string
	Name     string
	Position int
	Count    int
	// Visibility is "private", "everyone" or "group:<id>"; Mine is false
	// for a folder shared with the viewer by someone else (#298).
	Visibility string
	Mine       bool
}

// TagView is a tag with its usage count.
type TagView struct {
	Name  string
	Count int
}

// ListResponse is the output of ListBookmarks.
type ListResponse struct {
	Bookmarks []BookmarkView
	Folders   []FolderView
	Tags      []TagView
}
