package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/naoki-ito/news-app/backend/internal/middleware"
	"github.com/naoki-ito/news-app/backend/internal/repository"
)

type ArticlesHandler struct {
	repo *repository.ArticlesRepository
}

func NewArticlesHandler(repo *repository.ArticlesRepository) *ArticlesHandler {
	return &ArticlesHandler{repo: repo}
}

func (h *ArticlesHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	articles, err := h.repo.ListByDate(r.Context(), userID, date)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(articles)
}

func (h *ArticlesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	// Extract article SK from URL path
	sk := r.PathValue("id")
	if sk == "" {
		http.Error(w, `{"error":"article id is required"}`, http.StatusBadRequest)
		return
	}

	article, err := h.repo.GetByID(r.Context(), userID, sk)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	if article == nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(article)
}
