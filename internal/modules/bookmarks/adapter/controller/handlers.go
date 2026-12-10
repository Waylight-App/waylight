package controller

import (
	"fmt"
	"io"
	"net/http"

	"waylight/internal/modules/bookmarks/adapter/presenter"
	"waylight/internal/modules/bookmarks/domain"
	"waylight/internal/modules/bookmarks/usecase"
	"waylight/internal/shared/httpapi"
	"waylight/internal/shared/kernel"
)

// UseCases bundles the bookmarks input ports.
type UseCases struct {
	List         usecase.ListBookmarks
	Create       usecase.CreateBookmark
	Update       usecase.UpdateBookmark
	Delete       usecase.DeleteBookmark
	CreateFolder usecase.CreateFolder
	RenameFolder usecase.RenameFolder
	ShareFolder  usecase.ShareFolder
	DeleteFolder usecase.DeleteFolder
	Import       usecase.ImportBookmarks
	GetSettings  usecase.GetSettings
	SaveSettings usecase.SaveSettings
	Enrich       usecase.EnrichBookmark
	CheckLink    usecase.CheckLink
	Icon         usecase.GetIcon
	SetIcon      usecase.SetIcon
}

// Handlers serves the bookmarks endpoints.
type Handlers struct{ uc UseCases }

// NewHandlers returns bookmarks handlers.
func NewHandlers(uc UseCases) *Handlers { return &Handlers{uc: uc} }

func (d BookmarkInputDTO) toInput() usecase.Input {
	return usecase.Input{FolderID: d.FolderID, Title: d.Title, URL: d.URL, Description: d.Description, Tags: d.Tags}
}

// List handles GET /api/bookmarks?folder=…&tag=…&q=….
func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.uc.List.Execute(r.Context(), usecase.Filter{FolderID: q.Get("folder"), Tag: q.Get("tag"), Query: q.Get("q"),
		Broken: q.Get("status") == "broken", Duplicates: q.Get("status") == "duplicate"})
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.List(res))
}

// GetSettings handles GET /api/bookmarks/settings.
func (h *Handlers) GetSettings(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.GetSettings.Execute(r.Context())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Settings(res))
}

// SaveSettings handles PUT /api/bookmarks/settings.
func (h *Handlers) SaveSettings(w http.ResponseWriter, r *http.Request) {
	var dto SettingsInputDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.SaveSettings.Execute(r.Context(), usecase.SettingsView(dto))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Settings(res))
}

// Enrich handles POST /api/bookmarks/{id}/enrich.
func (h *Handlers) Enrich(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.Enrich.Execute(r.Context(), r.PathValue("id"))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Bookmark(res))
}

// CheckLink handles POST /api/bookmarks/{id}/check.
func (h *Handlers) CheckLink(w http.ResponseWriter, r *http.Request) {
	res, err := h.uc.CheckLink.Execute(r.Context(), r.PathValue("id"))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Bookmark(res))
}

// Icon handles GET /api/bookmarks/{id}/icon. Icons are raster images
// only; the headers keep a browser from interpreting them as anything else.
func (h *Handlers) Icon(w http.ResponseWriter, r *http.Request) {
	icon, err := h.uc.Icon.Execute(r.Context(), r.PathValue("id"))
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", icon.ContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(icon.Data)
}

// SetIcon handles PUT /api/bookmarks/{id}/icon with the image as the body.
// The type comes from the content, not from the request header.
func (h *Handlers) SetIcon(w http.ResponseWriter, r *http.Request) {
	// One byte more than allowed lets the domain refuse an oversized image.
	data, err := io.ReadAll(io.LimitReader(r.Body, domain.MaxIconBytes+1))
	if err != nil {
		httpapi.WriteDomainError(w, r, fmt.Errorf("read icon: %w", err))
		return
	}
	res, err := h.uc.SetIcon.Execute(r.Context(), r.PathValue("id"), http.DetectContentType(data), data)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Bookmark(res))
}

// Create handles POST /api/bookmarks.
func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	var dto BookmarkInputDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.Create.Execute(r.Context(), dto.toInput())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.Bookmark(res))
}

// Update handles PUT /api/bookmarks/{id}.
func (h *Handlers) Update(w http.ResponseWriter, r *http.Request) {
	var dto BookmarkInputDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.Update.Execute(r.Context(), r.PathValue("id"), dto.toInput())
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Bookmark(res))
}

// Delete handles DELETE /api/bookmarks/{id}.
func (h *Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.Delete.Execute(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CreateFolder handles POST /api/bookmarks/folders.
func (h *Handlers) CreateFolder(w http.ResponseWriter, r *http.Request) {
	var dto FolderInputDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.CreateFolder.Execute(r.Context(), dto.Name)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, presenter.Folder(res))
}

// ShareFolder handles PUT /api/bookmarks/folders/{id}/visibility (#298).
func (h *Handlers) ShareFolder(w http.ResponseWriter, r *http.Request) {
	var dto VisibilityDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.ShareFolder.Execute(r.Context(), r.PathValue("id"), dto.Visibility)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Folder(res))
}

// RenameFolder handles PATCH /api/bookmarks/folders/{id}.
func (h *Handlers) RenameFolder(w http.ResponseWriter, r *http.Request) {
	var dto FolderInputDTO
	if err := httpapi.DecodeJSON(w, r, &dto); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	res, err := h.uc.RenameFolder.Execute(r.Context(), r.PathValue("id"), dto.Name)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, presenter.Folder(res))
}

// DeleteFolder handles DELETE /api/bookmarks/folders/{id}.
func (h *Handlers) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	if err := h.uc.DeleteFolder.Execute(r.Context(), r.PathValue("id")); err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// maxImportBytes limits uploaded bookmark files.
const maxImportBytes = 8 << 20

// ImportResultDTO is returned by POST /api/bookmarks/import.
type ImportResultDTO struct {
	Created        int `json:"created"`
	SkippedInvalid int `json:"skippedInvalid"`
	SkippedExists  int `json:"skippedExists"`
	FoldersCreated int `json:"foldersCreated"`
}

// Import handles POST /api/bookmarks/import with a browser bookmark export
// (Netscape HTML) as body.
func (h *Handlers) Import(w http.ResponseWriter, r *http.Request) {
	items, err := ParseNetscape(http.MaxBytesReader(w, r.Body, maxImportBytes))
	if err != nil {
		httpapi.WriteDomainError(w, r, kernel.NewValidationError("file", "The file could not be read (max. 8 MB)."))
		return
	}
	if len(items) == 0 {
		httpapi.WriteDomainError(w, r, kernel.NewValidationError("file", "No bookmarks found. Please export your bookmarks as HTML from the browser."))
		return
	}
	res, err := h.uc.Import.Execute(r.Context(), items)
	if err != nil {
		httpapi.WriteDomainError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, ImportResultDTO(res))
}
