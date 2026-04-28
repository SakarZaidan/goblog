package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/user/goblog/internal/api/middleware"
	"github.com/user/goblog/internal/config"
	"github.com/user/goblog/internal/domain"
	"github.com/user/goblog/internal/repository"
)

type PostHandler struct {
	repo repository.PostRepository
	cfg  *config.Config
}

func NewPostHandler(repo repository.PostRepository, cfg *config.Config) *PostHandler {
	return &PostHandler{repo: repo, cfg: cfg}
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	var post domain.Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value(middleware.UserIDKey).(int)
	post.AuthorID = userID

	if err := h.repo.Create(r.Context(), &post); err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	post, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Failed to get post", http.StatusInternalServerError)
		return
	}
	if post == nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) List(w http.ResponseWriter, r *http.Request) {
	offsetStr := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")
	authorIDStr := r.URL.Query().Get("author_id")
	publishedStr := r.URL.Query().Get("published")

	offset, _ := strconv.Atoi(offsetStr)
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 {
		limit = 10
	}

	var authorID *int
	if authorIDStr != "" {
		if id, err := strconv.Atoi(authorIDStr); err == nil {
			authorID = &id
		}
	}

	var published *bool
	if publishedStr != "" {
		if p, err := strconv.ParseBool(publishedStr); err == nil {
			published = &p
		}
	}

	posts, err := h.repo.List(r.Context(), offset, limit, authorID, published)
	if err != nil {
		http.Error(w, "Failed to list posts", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	userID := r.Context().Value(middleware.UserIDKey).(int)
	if existing.AuthorID != userID {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}

	var post domain.Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	post.ID = id

	if err := h.repo.Update(r.Context(), &post); err != nil {
		http.Error(w, "Failed to update post", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	existing, err := h.repo.GetByID(r.Context(), id)
	if err != nil || existing == nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	userID := r.Context().Value(middleware.UserIDKey).(int)
	if existing.AuthorID != userID {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
