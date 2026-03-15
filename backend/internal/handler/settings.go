package handler

import (
	"encoding/json"
	"net/http"

	"github.com/naoki-ito/news-app/backend/internal/middleware"
	"github.com/naoki-ito/news-app/backend/internal/model"
	"github.com/naoki-ito/news-app/backend/internal/repository"
)

type SettingsHandler struct {
	repo *repository.SettingsRepository
}

func NewSettingsHandler(repo *repository.SettingsRepository) *SettingsHandler {
	return &SettingsHandler{repo: repo}
}

func (h *SettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	settings, err := h.repo.Get(r.Context(), userID)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	if settings == nil {
		settings = model.NewSettings(userID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(settings)
}

type UpdateSettingsRequest struct {
	PreferredTimes []model.PreferredTime `json:"preferred_times"`
	Genres         []string              `json:"genres"`
	AIProvider     string                `json:"ai_provider"`
	DeliveryEmail  string                `json:"delivery_email"`
}

func (h *SettingsHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req UpdateSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	settings, err := h.repo.Get(r.Context(), userID)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	if settings == nil {
		settings = model.NewSettings(userID)
	}

	settings.PreferredTimes = req.PreferredTimes
	settings.Genres = req.Genres
	settings.AIProvider = req.AIProvider
	settings.DeliveryEmail = req.DeliveryEmail

	if err := h.repo.Put(r.Context(), settings); err != nil {
		http.Error(w, `{"error":"failed to save settings"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(settings)
}
