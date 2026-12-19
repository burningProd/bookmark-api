package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"bookmark-api/internal/bookmark"
)

type Handler struct {
	store *bookmark.Store
}

func NewHandler(store *bookmark.Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /bookmarks", h.CreateBookmark)
	mux.HandleFunc("GET /bookmarks", h.ListBookmarks)
	mux.HandleFunc("GET /bookmarks/{id}", h.GetBookmark)
	mux.HandleFunc("DELETE /bookmarks/{id}", h.DeleteBookmark)
}

type createBookmarkRequest struct {
	URL   string   `json:"url"`
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

// CreateBookmark godoc
// @Summary      Create a bookmark
// @Description  Saves a new bookmark with optional tags
// @Tags         bookmarks
// @Accept       json
// @Produce      json
// @Param        bookmark  body      createBookmarkRequest  true  "Bookmark payload"
// @Success      201       {object}  bookmark.Bookmark
// @Failure      400       {object}  map[string]string
// @Router       /bookmarks [post]
func (h *Handler) CreateBookmark(w http.ResponseWriter, r *http.Request) {
	var req createBookmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.URL = strings.TrimSpace(req.URL)
	req.Title = strings.TrimSpace(req.Title)
	if req.URL == "" || req.Title == "" {
		writeError(w, http.StatusBadRequest, "url and title are required")
		return
	}

	b := h.store.Create(req.URL, req.Title, req.Tags)
	writeJSON(w, http.StatusCreated, b)
}

// ListBookmarks godoc
// @Summary      List bookmarks
// @Description  Returns all bookmarks, optionally filtered by tag
// @Tags         bookmarks
// @Produce      json
// @Param        tag  query     string  false  "Filter by tag"
// @Success      200  {array}   bookmark.Bookmark
// @Router       /bookmarks [get]
func (h *Handler) ListBookmarks(w http.ResponseWriter, r *http.Request) {
	tag := r.URL.Query().Get("tag")
	bookmarks := h.store.List(tag)
	writeJSON(w, http.StatusOK, bookmarks)
}

// GetBookmark godoc
// @Summary      Get a bookmark by ID
// @Tags         bookmarks
// @Produce      json
// @Param        id   path      string  true  "Bookmark ID"
// @Success      200  {object}  bookmark.Bookmark
// @Failure      404  {object}  map[string]string
// @Router       /bookmarks/{id} [get]
func (h *Handler) GetBookmark(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, err := h.store.Get(id)
	if err != nil {
		if errors.Is(err, bookmark.ErrNotFound) {
			writeError(w, http.StatusNotFound, "bookmark not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get bookmark")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// DeleteBookmark godoc
// @Summary      Delete a bookmark
// @Tags         bookmarks
// @Param        id   path  string  true  "Bookmark ID"
// @Success      204  "No Content"
// @Failure      404  {object}  map[string]string
// @Router       /bookmarks/{id} [delete]
func (h *Handler) DeleteBookmark(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.Delete(id); err != nil {
		if errors.Is(err, bookmark.ErrNotFound) {
			writeError(w, http.StatusNotFound, "bookmark not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete bookmark")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
